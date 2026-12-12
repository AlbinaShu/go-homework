package service

import (
	"context"
	"errors"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"go-homework/fintrack/auth/internal/domain"
)

const testSecret = "fintrack-test-secret-123456789012345"

type userRepo struct {
	users map[string]domain.User
}

func (r *userRepo) Create(
	ctx context.Context,
	user domain.User,
) (domain.User, error) {
	if _, exists := r.users[user.Login]; exists {
		return domain.User{}, domain.ErrUserExists
	}

	user.ID = int64(len(r.users) + 1)
	r.users[user.Login] = user

	return user, nil
}

func (r *userRepo) GetByLogin(
	ctx context.Context,
	login string,
) (domain.User, error) {
	user, exists := r.users[login]

	if !exists {
		return domain.User{}, domain.ErrInvalidCredentials
	}

	return user, nil
}

func TestRegister(t *testing.T) {
	ctx := context.Background()
	repo := &userRepo{users: make(map[string]domain.User)}

	svc, err := New(repo, testSecret)
	if err != nil {
		t.Fatal(err)
	}

	result, err := svc.Register(ctx, "student", "password123")
	if err != nil {
		t.Fatal(err)
	}

	if result.UserID != 1 || result.Login != "student" {
		t.Fatal("invalid registration result")
	}

	user := repo.users["student"]

	if user.PasswordHash == "password123" {
		t.Fatal("password is not hashed")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte("password123"),
	)

	if err != nil {
		t.Fatal("invalid password hash")
	}

	claims := &jwt.RegisteredClaims{}

	token, err := jwt.ParseWithClaims(
		result.Token,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			return []byte(testSecret), nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithIssuer("fintrack"),
		jwt.WithExpirationRequired(),
	)

	if err != nil || !token.Valid {
		t.Fatal("invalid JWT")
	}

	if claims.Subject != "1" {
		t.Fatal("invalid user ID in JWT")
	}

	_, err = svc.Register(ctx, "student", "password123")

	if !errors.Is(err, domain.ErrUserExists) {
		t.Fatal("expected duplicate user error")
	}
}

func TestLogin(t *testing.T) {
	ctx := context.Background()
	repo := &userRepo{users: make(map[string]domain.User)}

	svc, err := New(repo, testSecret)
	if err != nil {
		t.Fatal(err)
	}

	_, err = svc.Register(ctx, "student", "password123")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		login    string
		password string
		wantErr  bool
	}{
		{"valid credentials", "student", "password123", false},
		{"wrong password", "student", "wrongpassword", true},
		{"unknown user", "unknown", "password123", true},
		{"empty login", "", "password123", true},
		{"empty password", "student", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := svc.Login(ctx, tt.login, tt.password)

			if tt.wantErr {
				if !errors.Is(err, domain.ErrInvalidCredentials) {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if result.UserID != 1 || result.Token == "" {
				t.Fatal("invalid login result")
			}
		})
	}
}

func TestRegisterInvalidCredentials(t *testing.T) {
	tests := []struct {
		name     string
		login    string
		password string
	}{
		{"short login", "ab", "password123"},
		{"invalid login", "user name", "password123"},
		{"short password", "student", "123"},
		{"empty password", "student", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &userRepo{users: make(map[string]domain.User)}

			svc, err := New(repo, testSecret)
			if err != nil {
				t.Fatal(err)
			}

			_, err = svc.Register(
				context.Background(),
				tt.login,
				tt.password,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if len(repo.users) != 0 {
				t.Fatal("invalid user was saved")
			}
		})
	}
}

func TestInvalidSecret(t *testing.T) {
	_, err := New(nil, "short")

	if err == nil {
		t.Fatal("expected invalid secret error")
	}
}
