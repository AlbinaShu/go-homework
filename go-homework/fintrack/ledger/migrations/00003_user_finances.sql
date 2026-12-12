-- +goose Up
ALTER TABLE budgets
    ADD COLUMN user_id BIGINT REFERENCES users(id);

ALTER TABLE expenses
    ADD COLUMN user_id BIGINT REFERENCES users(id);

ALTER TABLE budgets
    DROP CONSTRAINT budgets_category_key;

ALTER TABLE budgets
    ADD CONSTRAINT budgets_user_category_key
    UNIQUE (user_id, category);

CREATE INDEX idx_expenses_user_category_date
    ON expenses(user_id, category, date);

-- +goose Down
DROP INDEX idx_expenses_user_category_date;

ALTER TABLE expenses DROP COLUMN user_id;

ALTER TABLE budgets
    DROP CONSTRAINT budgets_user_category_key;

ALTER TABLE budgets DROP COLUMN user_id;

ALTER TABLE budgets
    ADD CONSTRAINT budgets_category_key UNIQUE (category);
