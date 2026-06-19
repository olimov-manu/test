package handler

import (
	"net/http"

	"awesomeProject2/internal/repository"
)

type AnalyticsHandler struct {
	repo *repository.AnalyticsRepository
}

func NewAnalyticsHandler(r *repository.AnalyticsRepository) *AnalyticsHandler {
	return &AnalyticsHandler{repo: r}
}

func (h *AnalyticsHandler) TeamStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.repo.TeamStats(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, stats)
}

func (h *AnalyticsHandler) TopCreators(w http.ResponseWriter, r *http.Request) {
	creators, err := h.repo.TopCreatorsByTeam(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, creators)
}

func (h *AnalyticsHandler) OrphanedAssignments(w http.ResponseWriter, r *http.Request) {
	tasks, err := h.repo.OrphanedAssignments(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tasks)
}
