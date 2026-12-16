-- +goose Up
CREATE TABLE cache_versions (
    user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    report_version BIGINT NOT NULL DEFAULT 0,
    budget_version BIGINT NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE cache_versions;
