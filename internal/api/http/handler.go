package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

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

func sanitize(s string) (string, bool) {
	if !utf8.ValidString(s) {
		return "", false
	}
	if strings.Contains(s, "\x00") {
		return strings.ReplaceAll(s, "\x00", ""), true
	}
	return s, true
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

	safeName, ok := sanitize(*team.Name)
	if !ok {
		h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "invalid encoding")
		return
	}
	*team.Name = safeName

	if team.Members == nil {
		h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "members array is required")
		return
	}

	for i := range team.Members {
		if team.Members[i].ID == nil {
			h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "member user_id is required")
			return
		}
		safeID, ok := sanitize(*team.Members[i].ID)
		if !ok {
			h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "invalid encoding")
			return
		}
		*team.Members[i].ID = safeID

		if team.Members[i].Username == nil {
			h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "member username is required")
			return
		}
		safeUsername, ok := sanitize(*team.Members[i].Username)
		if !ok {
			h.respondError(w, http.StatusBadRequest, "TEAM_EXISTS", "invalid encoding")
			return
		}
		*team.Members[i].Username = safeUsername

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
	values := r.URL.Query()
	names, ok := values["team_name"]

	if !ok || len(names) == 0 || names[0] == "" {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "team_name is required")
		return
	}

	if len(names) > 1 {
		h.respondError(w, http.StatusBadRequest, "BAD_REQUEST", "multiple team_name parameters provided")
		return
	}

	name, valid := sanitize(names[0])
	if !valid {
		h.respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid encoding")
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

	safeID, valid := sanitize(req.UserID)
	if !valid {
		h.respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid encoding")
		return
	}
	req.UserID = safeID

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
	values := r.URL.Query()
	ids, ok := values["user_id"]

	if !ok || len(ids) == 0 || ids[0] == "" {
		h.respondError(w, http.StatusNotFound, "NOT_FOUND", "user_id is required")
		return
	}

	if len(ids) > 1 {
		h.respondError(w, http.StatusBadRequest, "BAD_REQUEST", "multiple user_id parameters provided")
		return
	}

	userID, valid := sanitize(ids[0])
	if !valid {
		h.respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid encoding")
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

	var valid bool
	pr.ID, valid = sanitize(pr.ID)
	if !valid {
		h.respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid encoding")
		return
	}
	pr.Name, valid = sanitize(pr.Name)
	if !valid {
		h.respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid encoding")
		return
	}
	pr.AuthorID, valid = sanitize(pr.AuthorID)
	if !valid {
		h.respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid encoding")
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

	safeID, valid := sanitize(req.ID)
	if !valid {
		h.respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid encoding")
		return
	}

	pr, err := h.service.MergePR(r.Context(), safeID)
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

	var valid bool
	req.PRID, valid = sanitize(req.PRID)
	if !valid {
		h.respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid encoding")
		return
	}
	req.OldUserID, valid = sanitize(req.OldUserID)
	if !valid {
		h.respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid encoding")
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
