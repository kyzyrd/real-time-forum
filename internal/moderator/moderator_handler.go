// Package moderator provides functionality for handling moderator requests
// and managing moderator-specific features.
package moderator

import (
	"errors"
	"forum/internal/models"
	"forum/internal/utils"
	"forum/internal/web"
	"net/http"
)

//--------------------------------------------------------------------------------------|

type Handler struct {
	Repo Repository
}

//--------------------------------------------------------------------------------------|

func (h *Handler) RequestModerator(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())

	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		return web.StatusError{Code: http.StatusMethodNotAllowed, Err: errors.New("Method not allowed")}
	}

	if r.Method == http.MethodGet {
		return web.StatusError{Code: http.StatusMethodNotAllowed, Err: errors.New("method not allowed")}
	}

	err := h.Repo.CreateModRequest(r.Context(), identity.ID)
	if err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}

//--------------------------------------------------------------------------------------|

func (h *Handler) ReportContent(w http.ResponseWriter, r *http.Request) error {
	identity := models.GetIdentity(r.Context())

	targetType := r.FormValue("target_type")
	targetID, err := utils.ParseInt(r.FormValue("target_id"))
	if err != nil {
		return web.StatusError{Code: http.StatusBadRequest, Err: errors.New("Invalid target ID")}
	}
	reason := r.FormValue("reason")
	description := r.FormValue("description")

	err = h.Repo.CreateReport(r.Context(), identity.ID, targetID, targetType, reason, description)
	if err != nil {
		return err
	}

	web.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	return nil
}
