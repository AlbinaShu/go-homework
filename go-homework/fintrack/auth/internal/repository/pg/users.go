package pg

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"go-homework/fintrack/auth/internal/domain"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO users (login, password_hash)
		VALUES ($1, $2)
		RETURNING id
	`, user.Login, user.PasswordHash).Scan(&user.ID)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, domain.ErrUserExists
		}

		return domain.User{}, err
	}

	return user, nil
}

func (r *UserRepository) GetByLogin(
	ctx context.Context,
	login string,
) (domain.User, error) {
	var user domain.User

	err := r.db.QueryRowContext(ctx, `
		SELECT id, login, password_hash
		FROM users
		WHERE login = $1
	`, login).Scan(
		&user.ID,
		&user.Login,
		&user.PasswordHash,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return domain.User{}, domain.ErrInvalidCredentials
	}

	if err != nil {
		return domain.User{}, err
	}

	return user, nil
}
