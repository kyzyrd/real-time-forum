// Package posts provides functionality for creating, editing, deleting,
// and managing forum posts with support for categories, likes/dislikes,
// and content moderation.
package posts

import (
	"errors"
	"log"
	"net/http"

	"forum/internal/audit"
	"forum/internal/auth"
	"forum/internal/categories"
	"forum/internal/models"
	"forum/internal/notifications"
	"forum/internal/utils"
	"forum/internal/validator"
	"forum/internal/web"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	Repo                Repository
	CategoriesRepo      categories.Repository
	NotificationService *notifications.Service
	Audit               *audit.Service
}

//--------------------------------------------------------------------------------------|
// GetPosts retrieves a paginated list of posts with optional filtering by category and status.
// Supports filtering by 'liked', 'created', or 'all' posts for the current user.
// Returns posts with associated categories and like/dislike counts.
//--------------------------------------------------------------------------------------|

func (h *Handler) GetPosts(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	limit := web.QueryInt(r, "limit", web.DefaultLimit)
	if limit > web.MaxLimit {
		limit = web.MaxLimit
	}
	offset := web.QueryInt(r, "offset", 0)
	if offset < 0 {
		offset = 0
	}

	categoryIDs := h.parseFilterCategoryIDs(r)
	filter := r.URL.Query().Get("filter")

	posts, err := h.Repo.GetPosts(r.Context(), identity.ID, identity.Role, categoryIDs, filter, limit, offset)
	if err != nil {
		return err
	}

	categoriesList, err := h.CategoriesRepo.GetCategories(r.Context())
	if err != nil {
		return err
	}

	selectedCatsMap := make(map[int]bool)
	for _, id := range categoryIDs {
		selectedCatsMap[id] = true
	}

	web.JSONResponse(w, http.StatusOK, map[string]any{
		"posts":            posts,
		"categories":       categoriesList,
		"FilterCategories": selectedCatsMap,
		"FilterType":       filter,
		"UserID":           identity.ID,
	})
	return nil
}

//--------------------------------------------------------------------------------------|
// GetPost retrieves a single post by ID along with its comments.
// Comments are organized hierarchically with depth limitations.
// Returns 404 if the post is not found.
//--------------------------------------------------------------------------------------|

func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	postID, err := web.RouteInt(r, web.SegmentPost)

	post, err := h.Repo.GetPost(r.Context(), postID, identity.ID, identity.Role)

	if err != nil {
		return err
	}

	commentsList, err := h.Repo.GetPostComments(r.Context(), postID, identity.ID, identity.Role)
	if err != nil {
		return err
	}

	organizedComments := models.OrganizeComments(commentsList, models.MaxCommentDepth)

	web.JSONResponse(w, http.StatusOK, map[string]any{
		"post":     post,
		"comments": organizedComments,
	})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {

	if r.Method == http.MethodGet {
		return web.StatusError{Code: http.StatusMethodNotAllowed, Err: errors.New("method not allowed")}
	}

	err := r.ParseMultipartForm(32 << 20)
	if err != nil && !errors.Is(err, http.ErrNotMultipart) {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	title := r.FormValue("title")
	body := r.FormValue("body")
	categoryIDs := parseCategoryIDs(r.Form["category_ids"])

	p := &models.Post{Title: title, Body: body}
	if err := p.Validate(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: err}
	}

	imageURL, err := web.HandleImageUpload(r, identity.ID)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			// No file uploaded, that's fine
		} else if errors.Is(err, validator.ErrImageTooBig) || errors.Is(err, validator.ErrInvalidImageFormat) {
			return err
		} else {
			return err
		}
	}

	isPrivileged := identity.Role == models.RoleModerator || identity.Role == models.RoleAdmin
	post, err := h.Repo.CreatePost(r.Context(), identity.ID, isPrivileged, title, body, categoryIDs, imageURL)
	if err != nil {
		return err
	}

	h.Audit.Log(r.Context(), r, identity.ID, "create_post", "post", post.ID, "Post created: "+post.Title)

	web.JSONResponse(w, http.StatusCreated, post)
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) EditPost(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {

	postID, err := web.RouteInt(r, web.SegmentPostEdit)
	if err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid post ID")}
	}

	post, err := h.Repo.GetPost(r.Context(), postID, identity.ID, identity.Role)
	if err != nil {
		return err
	}

	if post.UserID != identity.ID {
		return web.StatusError{Code: http.StatusForbidden, Err: errors.New("Forbidden: You do not own this post")}
	}

	if r.Method == http.MethodGet {
		categoriesList, err := h.CategoriesRepo.GetCategories(r.Context())
		if err != nil {
			return err
		}

		selectedCatsMap := make(map[int]bool)
		for _, cat := range post.Categories {
			selectedCatsMap[cat.ID] = true
		}

		web.JSONResponse(w, http.StatusOK, map[string]any{
			"post":                post,
			"categories":          categoriesList,
			"selected_categories": selectedCatsMap,
		})
		return nil
	}

	return h.handleEditPostPOST(w, r, post, identity)
}

//--------------------------------------------------------------------------------------|

func (h *Handler) handleEditPostPOST(w http.ResponseWriter, r *http.Request, post *models.Post, identity *models.UserIdentity) error {
	if err := r.ParseForm(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	title := r.FormValue("title")
	body := r.FormValue("body")
	categoryIDs := parseCategoryIDs(r.Form["category_ids"])

	p := &models.Post{Title: title, Body: body}
	if err := p.Validate(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: err}
	}

	if err := h.Repo.UpdatePost(r.Context(), post.ID, title, body, categoryIDs); err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|
// DeletePost handles the deletion of a post.
//--------------------------------------------------------------------------------------|

func (h *Handler) DeletePost(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {

	if err := r.ParseForm(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	postID := web.FormInt(r, "post_id", 0)
	if postID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid post ID")}
	}

	post, err := h.Repo.GetPost(r.Context(), postID, 0, "")
	if err != nil {
		return err
	}

	if !auth.CanManageContent(identity, post.UserID) {
		log.Printf("[security] user %d (role %s) attempted to delete post %d (author %d) without permission", identity.ID, identity.Role, postID, post.UserID)
		return web.StatusError{Code: http.StatusForbidden, Err: errors.New("Forbidden")}
	}

	if err := h.Repo.DeletePost(r.Context(), postID); err != nil {
		return err
	}

	h.Audit.Log(r.Context(), r, identity.ID, "delete_post", "post", postID, "Post deleted: "+post.Title)

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|
// Like handles voting (like/dislike) on posts and comments.
//--------------------------------------------------------------------------------------|

func (h *Handler) Like(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {

	if err := r.ParseForm(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	targetID := web.FormInt(r, "target_id", 0)
	if targetID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid target ID")}
	}
	targetType := r.FormValue("target_type")
	value := web.FormInt(r, "value", 0)

	if value != 1 && value != -1 && value != 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid vote value")}
	}

	if targetType != "post" && targetType != "comment" {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid target type")}
	}

	if err := h.Repo.Vote(r.Context(), identity.ID, targetID, targetType, value); err != nil {
		return err
	}

	if value != 0 {
		authorID, err := h.Repo.GetTargetAuthor(r.Context(), targetID, targetType)
		if err == nil && authorID > 0 {
			notifType := models.NotificationTypeLike
			if value == -1 {
				notifType = models.NotificationTypeDislike
			}
			h.NotificationService.Notify(r.Context(), authorID, identity.ID, identity.Username, targetType, targetID, notifType)
		}
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) parseFilterCategoryIDs(r *http.Request) []int {
	categoryIDs := parseCategoryIDs(r.URL.Query()["categories"])
	singleID := web.QueryInt(r, "category", 0)
	if singleID != 0 {
		found := false
		for _, id := range categoryIDs {
			if id == singleID {
				found = true
				break
			}
		}
		if !found {
			categoryIDs = append(categoryIDs, singleID)
		}
	}
	return categoryIDs
}

//--------------------------------------------------------------------------------------|

func parseCategoryIDs(ids []string) []int {
	result := make([]int, 0, len(ids))
	for _, idStr := range ids {
		if id, err := utils.ParseInt(idStr); err == nil && id != 0 {
			result = append(result, id)
		}
	}
	return result
}
