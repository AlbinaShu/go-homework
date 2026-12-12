package domain

import "context"

type UserRepository interface {
	Create(ctx context.Context, user User) (User, error)
	GetByLogin(ctx context.Context, login string) (User, error)
}
