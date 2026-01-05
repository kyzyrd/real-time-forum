// Package posts provides functionality for creating, editing, deleting,
// and managing forum posts with support for categories, likes/dislikes,
// and content moderation.
package posts

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"forum/internal/auth"
	"forum/internal/categories"
	"forum/internal/models"
	"forum/internal/notifications"
	"forum/internal/utils"
	"forum/internal/validator"
	"forum/internal/web"
	"forum/internal/websocket"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	Repo              Repository
	CategoriesRepo    categories.Repository
	NotificationsRepo notifications.Repository
	Hub               *websocket.Hub
}

//--------------------------------------------------------------------------------------|
// GetPosts retrieves a paginated list of posts with optional filtering by category and status.
// Supports filtering by 'liked', 'created', or 'all' posts for the current user.
// Returns posts with associated categories and like/dislike counts.
//--------------------------------------------------------------------------------------|

func (h *Handler) GetPosts(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())
	limit, offset := web.GetLimitOffset(r)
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

func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request) error {
	postID, err := web.ExtractIDFromPath(r.URL.Path, web.SegmentPost)
	if err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid post ID")}
	}

	identity := models.GetIdentity(r.Context())

	post, err := h.Repo.GetPost(r.Context(), postID, identity.ID)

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

func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())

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

	if err := validator.ValidatePostTitle(title); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: err}
	}
	if err := validator.ValidatePostBody(body); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: err}
	}

	imageURL, err := web.HandleImageUpload(r, identity.ID)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			// No file uploaded, that's fine
		} else if errors.Is(err, validator.ErrImageTooBig) || errors.Is(err, validator.ErrInvalidImageFormat) {
			return web.StatusError{Code: http.StatusBadRequest, Err: err}
		} else {
			return err
		}
	}

	isPrivileged := identity.Role == models.RoleModerator || identity.Role == models.RoleAdmin
	post, err := h.Repo.CreatePost(r.Context(), identity.ID, isPrivileged, title, body, categoryIDs, imageURL)
	if err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusCreated, post)
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) EditPost(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())

	postID, err := web.ExtractIDFromPath(r.URL.Path, web.SegmentPostEdit)
	if err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid post ID")}
	}

	post, err := h.Repo.GetPost(r.Context(), postID, identity.ID)
	if err != nil {
		return err
	}

	if post.UserID != identity.ID {
		return web.StatusError{Code: http.StatusForbidden, Err: errors.New("Forbidden: You do not own this post")}
	}

	if r.Method == http.MethodGet {
		return web.StatusError{Code: http.StatusMethodNotAllowed, Err: errors.New("Method not allowed")}
	}

	return h.handleEditPostPOST(w, r, post, identity)
}

//--------------------------------------------------------------------------------------|

//--------------------------------------------------------------------------------------|

func (h *Handler) handleEditPostPOST(w http.ResponseWriter, r *http.Request, post *models.Post, identity *models.UserIdentity) error {
	if err := r.ParseForm(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	title := r.FormValue("title")
	body := r.FormValue("body")
	categoryIDs := parseCategoryIDs(r.Form["category_ids"])

	if err := validator.ValidatePostTitle(title); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: err}
	}
	if err := validator.ValidatePostBody(body); err != nil {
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

func (h *Handler) DeletePost(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())

	if err := r.ParseForm(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	postID, err := utils.ParseInt(r.FormValue("post_id"))
	if err != nil || postID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid post ID")}
	}

	post, err := h.Repo.GetPost(r.Context(), postID, 0)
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

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|
// Like handles voting (like/dislike) on posts and comments.
//--------------------------------------------------------------------------------------|

func (h *Handler) Like(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())

	if err := r.ParseForm(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	targetID, err := utils.ParseInt(r.FormValue("target_id"))
	if err != nil || targetID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid target ID")}
	}
	targetType := r.FormValue("target_type")
	value, err := utils.ParseInt(r.FormValue("value"))
	if err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid vote value")}
	}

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
			h.NotificationsRepo.CreateNotification(r.Context(), authorID, identity.ID, targetType, targetID, notifType)

			// Real-time signal
			if h.Hub != nil {
				notif := map[string]interface{}{
					"type": "notification",
					"data": map[string]interface{}{
						"type":           notifType,
						"actor_username": identity.Username,
						"target_type":    targetType,
					},
				}
				b, _ := json.Marshal(notif)
				h.Hub.SendToUser(authorID, b)
			}
		}
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) parseFilterCategoryIDs(r *http.Request) []int {
	categoryIDs := parseCategoryIDs(r.URL.Query()["categories"])
	if singleID, err := utils.ParseInt(r.URL.Query().Get("category")); err == nil && singleID != 0 {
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

func parseCategoryIDs(ids []string) []int {
	result := make([]int, 0, len(ids))
	for _, idStr := range ids {
		if id, err := utils.ParseInt(idStr); err == nil && id != 0 {
			result = append(result, id)
		}
	}
	return result
}
