package service

import (
	"context"
	"errors"
	"testing"

	models "github.com/Guram-Gurych/ReviewerService/internal/model"
	"github.com/Guram-Gurych/ReviewerService/internal/repository/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func strPtr(s string) *string {
	return &s
}

func TestService_CreatePR(t *testing.T) {
	type testCase struct {
		name          string
		inputPR       *models.PullRequest
		mockBehavior  func(r *mocks.MockRepository, pr *models.PullRequest)
		checkResponse func(t *testing.T, pr *models.PullRequest, err error)
	}

	ctx := context.Background()
	authorID := "u1"
	teamName := "backend"

	active := true
	inactive := false

	u1 := models.User{ID: strPtr("u1"), Username: strPtr("Alice"), TeamName: strPtr(teamName), IsActive: &active}
	u2 := models.User{ID: strPtr("u2"), Username: strPtr("Bob"), TeamName: strPtr(teamName), IsActive: &active}
	u3 := models.User{ID: strPtr("u3"), Username: strPtr("Charlie"), TeamName: strPtr(teamName), IsActive: &active}
	u4 := models.User{ID: strPtr("u4"), Username: strPtr("Dave"), TeamName: strPtr(teamName), IsActive: &inactive}

	tests := []testCase{
		{
			name: "Success_AssignsTwoReviewers",
			inputPR: &models.PullRequest{
				ID:       "pr-1",
				Name:     "Feature A",
				AuthorID: authorID,
			},
			mockBehavior: func(r *mocks.MockRepository, pr *models.PullRequest) {
				r.EXPECT().GetUser(ctx, authorID).Return(&u1, nil)
				r.EXPECT().GetTeam(ctx, teamName).Return(&models.Team{
					Name:    strPtr(teamName),
					Members: []models.User{u1, u2, u3, u4},
				}, nil)
				r.EXPECT().PostPR(ctx, gomock.Any()).DoAndReturn(func(ctx context.Context, p *models.PullRequest) error {
					assert.Len(t, p.ReviewerIDs, 2)

					assert.NotContains(t, p.ReviewerIDs, *u1.ID)
					assert.NotContains(t, p.ReviewerIDs, *u4.ID)
					assert.Contains(t, p.ReviewerIDs, *u2.ID)
					assert.Contains(t, p.ReviewerIDs, *u3.ID)
					return nil
				})
			},
			checkResponse: func(t *testing.T, pr *models.PullRequest, err error) {
				assert.NoError(t, err)
				assert.NotNil(t, pr)
				assert.Len(t, pr.ReviewerIDs, 2)
			},
		},
		{
			name: "Success_NotEnoughCandidates",
			inputPR: &models.PullRequest{
				ID:       "pr-2",
				Name:     "Fix Bug",
				AuthorID: authorID,
			},
			mockBehavior: func(r *mocks.MockRepository, pr *models.PullRequest) {
				r.EXPECT().GetUser(ctx, authorID).Return(&u1, nil)
				r.EXPECT().GetTeam(ctx, teamName).Return(&models.Team{
					Name:    strPtr(teamName),
					Members: []models.User{u1, u2},
				}, nil)
				r.EXPECT().PostPR(ctx, gomock.Any()).DoAndReturn(func(ctx context.Context, p *models.PullRequest) error {
					assert.Len(t, p.ReviewerIDs, 1)
					assert.Equal(t, *u2.ID, p.ReviewerIDs[0])
					return nil
				})
			},
			checkResponse: func(t *testing.T, pr *models.PullRequest, err error) {
				assert.NoError(t, err)
				assert.Len(t, pr.ReviewerIDs, 1)
			},
		},
		{
			name: "Error_UserNotFound",
			inputPR: &models.PullRequest{
				ID:       "pr-3",
				Name:     "Bad User",
				AuthorID: "unknown",
			},
			mockBehavior: func(r *mocks.MockRepository, pr *models.PullRequest) {
				r.EXPECT().GetUser(ctx, "unknown").Return(nil, errors.New("not found"))
			},
			checkResponse: func(t *testing.T, pr *models.PullRequest, err error) {
				assert.Error(t, err)
				assert.Nil(t, pr)
				assert.Equal(t, "not found", err.Error())
			},
		},
		{
			name: "Error_DatabaseSaveFailed",
			inputPR: &models.PullRequest{
				ID:       "pr-4",
				Name:     "DB Error",
				AuthorID: authorID,
			},
			mockBehavior: func(r *mocks.MockRepository, pr *models.PullRequest) {
				r.EXPECT().GetUser(ctx, authorID).Return(&u1, nil)
				r.EXPECT().GetTeam(ctx, teamName).Return(&models.Team{
					Name:    strPtr(teamName),
					Members: []models.User{u1, u2, u3},
				}, nil)
				r.EXPECT().PostPR(ctx, gomock.Any()).Return(errors.New("db error"))
			},
			checkResponse: func(t *testing.T, pr *models.PullRequest, err error) {
				assert.Error(t, err)
				assert.Nil(t, pr)
				assert.Equal(t, "db error", err.Error())
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			repo := mocks.NewMockRepository(ctrl)
			tt.mockBehavior(repo, tt.inputPR)

			service := NewService(repo)

			got, err := service.CreatePR(ctx, tt.inputPR)

			tt.checkResponse(t, got, err)
		})
	}
}
