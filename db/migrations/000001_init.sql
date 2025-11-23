CREATE TABLE teams (
                       name VARCHAR(255) PRIMARY KEY
);

CREATE TABLE users (
                       id VARCHAR(255) PRIMARY KEY,
                       username VARCHAR(255) NOT NULL,
                       team_name VARCHAR(255) NOT NULL REFERENCES teams(name) ON DELETE CASCADE,
                       is_active BOOLEAN DEFAULT TRUE NOT NULL
);

CREATE INDEX idx_users_team_active ON users(team_name, is_active);

CREATE TABLE pull_requests (
                               id VARCHAR(255) PRIMARY KEY,
                               name TEXT NOT NULL,
                               author_id VARCHAR(255) NOT NULL REFERENCES users(id),
                               status VARCHAR(50) NOT NULL DEFAULT 'OPEN',
                               created_at TIMESTAMPTZ DEFAULT NOW(),
                               merged_at TIMESTAMPTZ
);

CREATE TABLE pr_reviewers (
                              pr_id VARCHAR(255) REFERENCES pull_requests(id) ON DELETE CASCADE,
                              reviewer_id VARCHAR(255) REFERENCES users(id),
                              PRIMARY KEY (pr_id, reviewer_id)
);

CREATE INDEX idx_pr_reviewers_user ON pr_reviewers(reviewer_id);
