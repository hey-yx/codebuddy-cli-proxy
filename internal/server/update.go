package server

import (
	"context"
	"errors"
	"net/http"
	"time"

	"codebuddy-cli-proxy/internal/updater"
)

func (s *Server) SetUpdater(u *updater.Manager) {
	s.updater = u
}

func (s *Server) getUpdater() *updater.Manager {
	if s.updater != nil {
		return s.updater
	}
	return updater.NewManager(updater.Options{
		Config: s.cfg,
	})
}

func (s *Server) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.getUpdater().Status())
}

func (s *Server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	st := s.getUpdater().Check(ctx, true)
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleUpdateInstall(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	st, err := s.getUpdater().StartInstall(ctx)
	if err != nil {
		code := "update_failed"
		httpStatus := http.StatusBadRequest
		switch {
		case errors.Is(err, updater.ErrBusy):
			code = "update_busy"
			httpStatus = http.StatusConflict
		case errors.Is(err, updater.ErrCannotSelf):
			code = "self_update_unsupported"
			httpStatus = http.StatusBadRequest
		case errors.Is(err, updater.ErrNoUpdate):
			code = "no_update_available"
			httpStatus = http.StatusBadRequest
		}
		writeJSON(w, httpStatus, map[string]any{
			"error": map[string]any{
				"message": err.Error(),
				"type":    code,
				"code":    code,
			},
			"status": st,
		})
		return
	}
	writeJSON(w, http.StatusAccepted, st)
}
