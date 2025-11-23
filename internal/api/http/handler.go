package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/Guram-Gurych/ReviewerService/internal/apperror"
	models "github.com/Guram-Gurych/ReviewerService/internal/model"
	"github.com/Guram-Gurych/ReviewerService/internal/service"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	service   *service.Service
	validator *validator.Validate
}

func NewHandler(service *service.Service) *Handler {
	return &Handler{
		service:   service,
		validator: validator.New(),
	}
}

func (h *Handler) respondError(w http.ResponseWriter, code int, enumCode string, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]string{
			"code":    enumCode,
			"message": message,
		},
	})
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperror.ErrTeamNotFound),
		errors.Is(err, apperror.ErrUserNotFound),
		errors.Is(err, apperror.ErrPRNotFound):
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())

	case errors.Is(err, apperror.ErrTeamExists):
		h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", err.Error())

	case errors.Is(err, apperror.ErrPRExists):
		h.respondError(w, http.StatusConflict, "PR_EXISTS", err.Error())

	case errors.Is(err, apperror.ErrPRMerged):
		h.respondError(w, http.StatusConflict, "PR_MERGED", err.Error())

	case errors.Is(err, apperror.ErrReviewerNotAssigned):
		h.respondError(w, http.StatusConflict, "NOT_ASSIGNED", err.Error())

	case errors.Is(err, apperror.ErrNoActiveCandidates):
		h.respondError(w, http.StatusConflict, "NO_CANDIDATE", err.Error())

	default:
		h.respondError(w, http.StatusInternalServerError, "NOT_FOUND", "internal server error")
	}
}

func containsNullByte(s string) bool {
	return strings.Contains(s, "\x00")
}

func (h *Handler) createTeam(w http.ResponseWriter, r *http.Request) {
	var team models.Team
	if err := json.NewDecoder(r.Body).Decode(&team); err != nil {
		h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "invalid request body")
		return
	}

	if team.Name == nil {
		h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "team_name is required")
		return
	}
	if containsNullByte(*team.Name) {
		h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "invalid chars in team_name")
		return
	}

	if team.Members == nil {
		h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "members array is required")
		return
	}

	for i := range team.Members {
		if team.Members[i].ID == nil {
			h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "member user_id is required")
			return
		}
		if containsNullByte(*team.Members[i].ID) {
			h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "invalid chars in user_id")
			return
		}

		if team.Members[i].Username == nil {
			h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "member username is required")
			return
		}
		if containsNullByte(*team.Members[i].Username) {
			h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "invalid chars in username")
			return
		}

		team.Members[i].TeamName = team.Name
	}

	if err := h.validator.Struct(team); err != nil {
		h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", err.Error())
		return
	}

	createdTeam, err := h.service.CreateTeam(r.Context(), &team)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.respondJSON(w, http.StatusCreated, map[string]interface{}{"team": createdTeam})
}

func (h *Handler) getTeam(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("team_name")
	if name == "" {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "team_name is required")
		return
	}
	if containsNullByte(name) {
		h.respondError(w, http.StatusBadRequest, "NOT_FOUND", "invalid chars in team_name")
		return
	}

	team, err := h.service.GetTeam(r.Context(), name)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, team)
}

func (h *Handler) setUserActive(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID   string `json:"user_id" validate:"required"`
		IsActive *bool  `json:"is_active" validate:"required"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "invalid request body")
		return
	}

	if containsNullByte(req.UserID) {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "invalid chars in user_id")
		return
	}

	if err := h.validator.Struct(req); err != nil {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	user, err := h.service.SetUserActive(r.Context(), req.UserID, *req.IsActive)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{"user": user})
}

func (h *Handler) getUserPRs(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")

	if userID == "" {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "user_id is required")
		return
	}

	if containsNullByte(userID) {
		h.respondError(w, http.StatusBadRequest, "NOT_FOUND", "invalid user_id format")
		return
	}

	prs, err := h.service.GetUserPRs(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	type prShort struct {
		ID       string `json:"pull_request_id"`
		Name     string `json:"pull_request_name"`
		AuthorID string `json:"author_id"`
		Status   string `json:"status"`
	}

	shortList := make([]prShort, 0, len(prs))
	for _, p := range prs {
		shortList = append(shortList, prShort{
			ID:       p.ID,
			Name:     p.Name,
			AuthorID: p.AuthorID,
			Status:   string(p.Status),
		})
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"user_id":       userID,
		"pull_requests": shortList,
	})
}

func (h *Handler) createPR(w http.ResponseWriter, r *http.Request) {
	var pr models.PullRequest
	if err := json.NewDecoder(r.Body).Decode(&pr); err != nil {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "invalid json")
		return
	}

	if containsNullByte(pr.ID) || containsNullByte(pr.Name) || containsNullByte(pr.AuthorID) {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "invalid characters in input")
		return
	}

	if err := h.validator.Struct(pr); err != nil {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}

	createdPR, err := h.service.CreatePR(r.Context(), &pr)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.respondJSON(w, http.StatusCreated, map[string]interface{}{"pr": createdPR})
}

func (h *Handler) mergePR(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"pull_request_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "invalid json")
		return
	}

	if containsNullByte(req.ID) {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "invalid characters in id")
		return
	}

	pr, err := h.service.MergePR(r.Context(), req.ID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{"pr": pr})
}

func (h *Handler) reassignReviewer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PRID      string `json:"pull_request_id"`
		OldUserID string `json:"old_user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "invalid json")
		return
	}

	if containsNullByte(req.PRID) || containsNullByte(req.OldUserID) {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "invalid characters in input")
		return
	}

	pr, newReviewer, err := h.service.ReassignReviewer(r.Context(), req.PRID, req.OldUserID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, map[string]interface{}{
		"pr":          pr,
		"replaced_by": newReviewer,
	})
}

func (h *Handler) respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func (h *Handler) getStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetStatistics(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}

	h.respondJSON(w, http.StatusOK, stats)
}
