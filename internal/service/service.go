package service

import (
	"context"
	"crypto/rand"
	"math/big"

	"github.com/Guram-Gurych/ReviewerService/internal/apperror"
	models "github.com/Guram-Gurych/ReviewerService/internal/model"
	"github.com/Guram-Gurych/ReviewerService/internal/repository"
)

type Service struct {
	repo repository.Repository
}

func NewService(repo repository.Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) secureRandomInt(max int) int {
	if max <= 0 {
		return 0
	}
	nBig, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0
	}
	return int(nBig.Int64())
}

func (s *Service) CreateTeam(ctx context.Context, team *models.Team) (*models.Team, error) {
	return s.repo.PostTeam(ctx, team)
}

func (s *Service) GetTeam(ctx context.Context, name string) (*models.Team, error) {
	return s.repo.GetTeam(ctx, name)
}

func (s *Service) SetUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error) {
	return s.repo.PutUserActive(ctx, userID, isActive)
}

func (s *Service) GetUserPRs(ctx context.Context, userID string) ([]models.PullRequest, error) {
	return s.repo.GetUserPRs(ctx, userID)
}

func (s *Service) CreatePR(ctx context.Context, pr *models.PullRequest) (*models.PullRequest, error) {
	author, err := s.repo.GetUser(ctx, pr.AuthorID)
	if err != nil {
		return nil, err
	}

	teamName := ""
	if author.TeamName != nil {
		teamName = *author.TeamName
	}

	team, err := s.repo.GetTeam(ctx, teamName)
	if err != nil {
		return nil, err
	}

	candidates := make([]string, 0, len(team.Members))
	for _, member := range team.Members {
		isActive := member.IsActive != nil && *member.IsActive

		if member.ID != nil && *member.ID != pr.AuthorID && isActive {
			candidates = append(candidates, *member.ID)
		}
	}

	limit := 2
	if len(candidates) < limit {
		limit = len(candidates)
	}

	for i := 0; i < limit; i++ {
		randomIndex := s.secureRandomInt(len(candidates))
		pr.ReviewerIDs = append(pr.ReviewerIDs, candidates[randomIndex])
		candidates[randomIndex] = candidates[len(candidates)-1]
		candidates = candidates[:len(candidates)-1]
	}

	if err := s.repo.PostPR(ctx, pr); err != nil {
		return nil, err
	}

	return pr, nil
}

func (s *Service) MergePR(ctx context.Context, prID string) (*models.PullRequest, error) {
	return s.repo.PostMergePR(ctx, prID)
}

func (s *Service) ReassignReviewer(ctx context.Context, prID, oldUserID string) (*models.PullRequest, string, error) {
	pr, err := s.repo.GetPR(ctx, prID)
	if err != nil {
		return nil, "", err
	}

	if pr.Status == models.StatusMerged {
		return nil, "", apperror.ErrPRMerged
	}

	isAssigned := false
	for _, rev := range pr.ReviewerIDs {
		if rev == oldUserID {
			isAssigned = true
			break
		}
	}
	if !isAssigned {
		return nil, "", apperror.ErrReviewerNotAssigned
	}

	oldUser, err := s.repo.GetUser(ctx, oldUserID)
	if err != nil {
		return nil, "", err
	}

	teamName := ""
	if oldUser.TeamName != nil {
		teamName = *oldUser.TeamName
	}

	team, err := s.repo.GetTeam(ctx, teamName)
	if err != nil {
		return nil, "", err
	}

	candidates := make([]string, 0)
	for _, member := range team.Members {
		isActive := member.IsActive != nil && *member.IsActive

		if member.ID == nil {
			continue
		}

		memberID := *member.ID

		if !isActive {
			continue
		} else if memberID == pr.AuthorID {
			continue
		} else if memberID == oldUserID {
			continue
		}

		alreadyReviewing := false
		for _, currentRev := range pr.ReviewerIDs {
			if currentRev == memberID {
				alreadyReviewing = true
				break
			}
		}
		if alreadyReviewing {
			continue
		}

		candidates = append(candidates, memberID)
	}

	if len(candidates) == 0 {
		return nil, "", apperror.ErrNoActiveCandidates
	}

	newReviewerID := candidates[s.secureRandomInt(len(candidates))]

	err = s.repo.PostReassignReviewer(ctx, prID, oldUserID, newReviewerID)
	if err != nil {
		return nil, "", err
	}

	for i, rev := range pr.ReviewerIDs {
		if rev == oldUserID {
			pr.ReviewerIDs[i] = newReviewerID
			break
		}
	}

	return pr, newReviewerID, nil
}

func (s *Service) GetStatistics(ctx context.Context) (*models.Statistics, error) {
	return s.repo.GetStatistics(ctx)
}
