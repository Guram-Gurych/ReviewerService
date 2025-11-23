package repository

import (
	"context"
	models "github.com/Guram-Gurych/ReviewerService/internal/model"
)

//go:generate mockgen -source=interface.go -destination=mocks/mock_repository.go -package=mocks
type Repository interface {
	GetUser(ctx context.Context, id string) (*models.User, error)
	PostTeam(ctx context.Context, team *models.Team) (*models.Team, error)
	GetTeam(ctx context.Context, name string) (*models.Team, error)
	PutUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error)
	GetUserPRs(ctx context.Context, userID string) ([]models.PullRequest, error)
	PostPR(ctx context.Context, pr *models.PullRequest) error
	GetPR(ctx context.Context, id string) (*models.PullRequest, error)
	PostMergePR(ctx context.Context, id string) (*models.PullRequest, error)
	PostReassignReviewer(ctx context.Context, prID, oldReviewerID, newReviewerID string) error
	GetStatistics(ctx context.Context) (*models.Statistics, error)
}
