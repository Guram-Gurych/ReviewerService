package models

import "time"

type PRStatus string

const (
	StatusOpen   PRStatus = "OPEN"
	StatusMerged PRStatus = "MERGED"
)

type User struct {
	ID       *string `json:"user_id" db:"id"`
	Username *string `json:"username" db:"username"`
	IsActive *bool   `json:"is_active" db:"is_active" validate:"required"`
	TeamName *string `json:"team_name" db:"team_name"`
}

type Team struct {
	Name    *string `json:"team_name" db:"name"`
	Members []User  `json:"members" db:"-" validate:"dive"`
}

type PullRequest struct {
	ID          string     `json:"pull_request_id" db:"id"`
	Name        string     `json:"pull_request_name" db:"name" validate:"required"`
	AuthorID    string     `json:"author_id" db:"author_id" validate:"required"`
	Status      PRStatus   `json:"status,omitempty" db:"status" validate:"oneof=OPEN MERGED"`
	ReviewerIDs []string   `json:"assigned_reviewers" db:"-"`
	CreatedAt   *time.Time `json:"createdAt,omitempty" db:"created_at"`
	MergedAt    *time.Time `json:"mergedAt,omitempty" db:"merged_at"`
}

type ReviewerStat struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	Count    int    `json:"review_count"`
}

type Statistics struct {
	TotalUsers   int            `json:"total_users"`
	TotalPRs     int            `json:"total_prs"`
	TopReviewers []ReviewerStat `json:"top_reviewers"`
}
