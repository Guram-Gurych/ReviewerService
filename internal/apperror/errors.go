package apperror

import "errors"

var (
	ErrTeamNotFound = errors.New("team not found")
	ErrUserNotFound = errors.New("user not found")
	ErrPRNotFound   = errors.New("pull request not found")
)

var (
	ErrTeamExists          = errors.New("team already exists")
	ErrPRExists            = errors.New("pull request already exists")
	ErrReviewerNotAssigned = errors.New("reviewer is not assigned to this PR")
	ErrPRMerged            = errors.New("cannot reassign on merged PR")
	ErrNoActiveCandidates  = errors.New("no active candidates in team")
)
