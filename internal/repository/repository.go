package repository

import (
	"context"
	"errors"
	"github.com/Guram-Gurych/ReviewerService/internal/apperror"
	models "github.com/Guram-Gurych/ReviewerService/internal/model"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DBRepository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *DBRepository {
	return &DBRepository{db: db}
}

func (r *DBRepository) GetUser(ctx context.Context, id string) (*models.User, error) {
	user := &models.User{}
	query := "SELECT id, username, team_name, is_active FROM users WHERE id = $1"
	err := r.db.QueryRow(ctx, query, id).Scan(&user.ID, &user.Username, &user.TeamName, &user.IsActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrUserNotFound
		}
		return nil, err
	}
	return user, nil
}

func (r *DBRepository) PostTeam(ctx context.Context, team *models.Team) (*models.Team, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := "INSERT INTO teams (name) VALUES ($1) ON CONFLICT (name) DO NOTHING"
	_, err = tx.Exec(ctx, query, team.Name)
	if err != nil {
		return nil, err
	}

	query = `INSERT INTO users (id, username, team_name, is_active)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (id) DO UPDATE
			 SET username = EXCLUDED.username,
			     team_name = EXCLUDED.team_name,
			     is_active = EXCLUDED.is_active`

	for i := range team.Members {
		team.Members[i].TeamName = team.Name

		_, err := tx.Exec(ctx, query,
			team.Members[i].ID,
			team.Members[i].Username,
			team.Name,
			team.Members[i].IsActive,
		)
		if err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return team, nil
}

func (r *DBRepository) GetTeam(ctx context.Context, name string) (*models.Team, error) {
	team := &models.Team{Name: &name}

	var ok bool
	query := "SELECT EXISTS(SELECT 1 FROM teams WHERE name = $1)"
	err := r.db.QueryRow(ctx, query, name).Scan(&ok)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, apperror.ErrTeamNotFound
	}

	query = "SELECT id, username, team_name, is_active FROM users WHERE team_name = $1"
	rows, err := r.db.Query(ctx, query, name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.TeamName, &user.IsActive); err != nil {
			return nil, err
		}
		team.Members = append(team.Members, user)
	}

	return team, nil
}

func (r *DBRepository) PutUserActive(ctx context.Context, userID string, isActive bool) (*models.User, error) {
	var user models.User
	query := `UPDATE users SET is_active = $2 
		WHERE id = $1 
		RETURNING id, username, team_name, is_active`
	err := r.db.QueryRow(ctx, query, userID, isActive).Scan(&user.ID, &user.Username, &user.TeamName, &user.IsActive)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (r *DBRepository) GetUserPRs(ctx context.Context, userID string) ([]models.PullRequest, error) {
	query := `
		SELECT pr.id, pr.name, pr.author_id, pr.status 
		FROM pull_requests pr
		JOIN pr_reviewers rev ON pr.id = rev.pr_id
		WHERE rev.reviewer_id = $1`
	rows, err := r.db.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prs []models.PullRequest
	for rows.Next() {
		var pr models.PullRequest
		if err := rows.Scan(&pr.ID, &pr.Name, &pr.AuthorID, &pr.Status); err != nil {
			return nil, err
		}
		prs = append(prs, pr)
	}
	return prs, nil
}

func (r *DBRepository) PostPR(ctx context.Context, pr *models.PullRequest) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `INSERT INTO pull_requests (id, name, author_id, status, created_at)
			  VALUES ($1, $2, $3, $4, $5)`
	createdAt := time.Now()
	if pr.CreatedAt != nil {
		createdAt = *pr.CreatedAt
	}

	_, err = tx.Exec(ctx, query, pr.ID, pr.Name, pr.AuthorID, "OPEN", createdAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperror.ErrPRExists
		}
		return err
	}

	query = "INSERT INTO pr_reviewers (pr_id, reviewer_id) VALUES ($1, $2)"
	for _, reviewerID := range pr.ReviewerIDs {
		_, err := tx.Exec(ctx, query, pr.ID, reviewerID)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (r *DBRepository) GetPR(ctx context.Context, id string) (*models.PullRequest, error) {
	pr := &models.PullRequest{}

	query := `SELECT id, name, author_id, status, created_at, merged_at 
			  FROM pull_requests WHERE id = $1`
	err := r.db.QueryRow(ctx, query, id).Scan(&pr.ID, &pr.Name, &pr.AuthorID, &pr.Status, &pr.CreatedAt, &pr.MergedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, apperror.ErrPRNotFound
		}
		return nil, err
	}

	query = "SELECT reviewer_id FROM pr_reviewers WHERE pr_id = $1"
	rows, err := r.db.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var revID string
		if err := rows.Scan(&revID); err != nil {
			return nil, err
		}
		pr.ReviewerIDs = append(pr.ReviewerIDs, revID)
	}

	return pr, nil
}

func (r *DBRepository) PostMergePR(ctx context.Context, prID string) (*models.PullRequest, error) {
	query := `UPDATE pull_requests 
			  SET status = 'MERGED', merged_at = COALESCE(merged_at, NOW())
			  WHERE id = $1`
	_, err := r.db.Exec(ctx, query, prID)
	if err != nil {
		return nil, err
	}

	return r.GetPR(ctx, prID)
}

func (r *DBRepository) PostReassignReviewer(ctx context.Context, prID, oldRevID, newRevID string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var status string
	err = tx.QueryRow(ctx, "SELECT status FROM pull_requests WHERE id = $1 FOR UPDATE", prID).Scan(&status)
	if err != nil {
		return err
	}

	if status == "MERGED" {
		return apperror.ErrPRMerged
	}

	query := "DELETE FROM pr_reviewers WHERE pr_id = $1 AND reviewer_id = $2"
	tag, err := tx.Exec(ctx, query, prID, oldRevID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return apperror.ErrReviewerNotAssigned
	}

	query = "INSERT INTO pr_reviewers (pr_id, reviewer_id) VALUES ($1, $2)"
	_, err = tx.Exec(ctx, query, prID, newRevID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *DBRepository) GetStatistics(ctx context.Context) (*models.Statistics, error) {
	stats := &models.Statistics{}

	query := "SELECT COUNT(*) FROM users"
	err := r.db.QueryRow(ctx, query).Scan(&stats.TotalUsers)
	if err != nil {
		return nil, err
	}

	err = r.db.QueryRow(ctx, "SELECT COUNT(*) FROM pull_requests").Scan(&stats.TotalPRs)
	if err != nil {
		return nil, err
	}

	query = `
		SELECT r.reviewer_id, u.username, COUNT(*) as cnt
		FROM pr_reviewers r
		JOIN users u ON r.reviewer_id = u.id
		GROUP BY r.reviewer_id, u.username
		ORDER BY cnt DESC
		LIMIT 10
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var stat models.ReviewerStat
		if err := rows.Scan(&stat.UserID, &stat.Username, &stat.Count); err != nil {
			return nil, err
		}
		stats.TopReviewers = append(stats.TopReviewers, stat)
	}

	if stats.TopReviewers == nil {
		stats.TopReviewers = make([]models.ReviewerStat, 0)
	}

	return stats, nil
}
