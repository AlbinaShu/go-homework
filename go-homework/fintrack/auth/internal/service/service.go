package service

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"go-homework/fintrack/auth/internal/domain"
)

type AuthResult struct {
	UserID int64
	Login  string
	Token  string
}

type Service struct {
	users     domain.UserRepository
	jwtSecret []byte
}

func New(users domain.UserRepository, secret string) (*Service, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT secret must contain at least 32 bytes")
	}

	return &Service{
		users:     users,
		jwtSecret: []byte(secret),
	}, nil
}

func (s *Service) Register(
	ctx context.Context,
	login, password string,
) (AuthResult, error) {
	if err := domain.ValidateCredentials(login, password); err != nil {
		return AuthResult{}, err
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return AuthResult{}, err
	}

	user, err := s.users.Create(ctx, domain.User{
		Login:        login,
		PasswordHash: string(hash),
	})

	if err != nil {
		return AuthResult{}, err
	}

	return s.createAuthResult(user)
}

func (s *Service) Login(
	ctx context.Context,
	login, password string,
) (AuthResult, error) {
	if err := domain.ValidateCredentials(login, password); err != nil {
		return AuthResult{}, domain.ErrInvalidCredentials
	}

	user, err := s.users.GetByLogin(ctx, login)
	if err != nil {
		return AuthResult{}, err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
		return AuthResult{}, domain.ErrInvalidCredentials
	}

	return s.createAuthResult(user)
}

func (s *Service) createAuthResult(
	user domain.User,
) (AuthResult, error) {
	now := time.Now()

	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(user.ID, 10),
		Issuer:    "fintrack",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		UserID: user.ID,
		Login:  user.Login,
		Token:  signedToken,
	}, nil
}
