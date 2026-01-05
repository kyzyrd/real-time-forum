// Package categories provides functionality for managing post categories
// including creation, listing, and assignment to posts.
package categories

import (
	"errors"
	"net/http"

	"forum/internal/models"
	"forum/internal/validator"
	"forum/internal/web"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	Repo Repository
}

//--------------------------------------------------------------------------------------|

func (h *Handler) List(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())

	categoriesList, err := h.Repo.GetCategories(r.Context())
	if err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]any{
		"categories": categoriesList,
		"UserID":     identity.ID,
		"UserRole":   identity.Role,
	})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) error {

	if r.Method == http.MethodGet {
		return web.StatusError{Code: http.StatusMethodNotAllowed, Err: errors.New("method not allowed")}
	}

	if err := r.ParseForm(); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid form data")}
	}

	name := r.FormValue("name")
	if err := validator.ValidateCategoryName(name); err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: err}
	}
	_, err := h.Repo.CreateCategory(r.Context(), name)
	if err != nil {
		if errors.Is(err, models.ErrUniqueConstraint) {
			return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("A category with this name already exists")}
		}
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}
