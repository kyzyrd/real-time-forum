// Package posts provides functionality for creating, editing, deleting,
// and managing forum posts with support for categories, likes/dislikes,
// and content moderation.
package posts

import (
	"errors"
	"net/http"

	"forum/internal/models"
	"forum/internal/utils"
	"forum/internal/validator"
	"forum/internal/web"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	UseCase UseCase
}

//--------------------------------------------------------------------------------------|
// GetPosts retrieves a paginated list of posts with optional filtering by category and status.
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

	posts, categoriesList, selectedCatsMap, err := h.UseCase.GetPosts(r.Context(), identity.ID, identity.Role, categoryIDs, filter, limit, offset)
	if err != nil {
		return err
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
//--------------------------------------------------------------------------------------|

func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	postID, err := web.RouteInt(r, web.SegmentPost)
	if err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid post ID")}
	}

	post, organizedComments, err := h.UseCase.GetPost(r.Context(), postID, identity.ID, identity.Role)
	if err != nil {
		return err
	}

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
	if err := validator.ValidatePost(p); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: err}
	}

	var imageURL string
	file, header, err := r.FormFile("image")
	if err == nil {
		defer file.Close()
		// Basic validation in handler before passing to usecase
		if header.Size > web.MaxImageSize {
			return web.StatusError{Code: http.StatusBadRequest, Err: models.ErrImageTooBig}
		}

		imageURL, err = h.UseCase.UploadImage(r.Context(), identity.ID, header.Filename, file)
		if err != nil {
			return err
		}
	} else if !errors.Is(err, http.ErrMissingFile) && !errors.Is(err, http.ErrNotMultipart) {
		return err
	}

	post, err := h.UseCase.CreatePost(r.Context(), identity.ID, identity.Role, title, body, categoryIDs, imageURL, r)
	if err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusCreated, post)
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) EditPost(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	postID, err := web.RouteInt(r, web.SegmentPostEdit)
	if err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid post ID")}
	}

	post, _, err := h.UseCase.GetPost(r.Context(), postID, identity.ID, identity.Role)
	if err != nil {
		return err
	}

	if post.UserID != identity.ID {
		return web.StatusError{Code: http.StatusForbidden, Err: errors.New("Forbidden: You do not own this post")}
	}

	if r.Method == http.MethodGet {
		_, categoriesList, _, err := h.UseCase.GetPosts(r.Context(), identity.ID, identity.Role, nil, "", 0, 0)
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

	if err := r.ParseForm(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	title := r.FormValue("title")
	body := r.FormValue("body")
	categoryIDs := parseCategoryIDs(r.Form["category_ids"])

	p := &models.Post{Title: title, Body: body}
	if err := validator.ValidatePost(p); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: err}
	}

	if err := h.UseCase.UpdatePost(r.Context(), postID, identity.ID, title, body, categoryIDs); err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) DeletePost(w http.ResponseWriter, r *http.Request, identity *models.UserIdentity) error {
	if err := r.ParseForm(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	postID := web.FormInt(r, "post_id", 0)
	if postID == 0 {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid post ID")}
	}

	if err := h.UseCase.DeletePost(r.Context(), postID, identity.ID, identity.Role, identity.Username, r); err != nil {
		if err.Error() == "forbidden" {
			return web.StatusError{Code: http.StatusForbidden, Err: errors.New("Forbidden")}
		}
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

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

	if err := h.UseCase.Vote(r.Context(), identity.ID, identity.Username, targetID, targetType, value, r); err != nil {
		return err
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
