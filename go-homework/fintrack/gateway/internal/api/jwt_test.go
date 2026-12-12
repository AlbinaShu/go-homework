package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/metadata"
)

func TestJWTMiddleware(t *testing.T) {
	secret := "test-secret-with-at-least-32-bytes"

	createToken := func(
		subject string,
		issuer string,
		expires time.Time,
		key string,
		method jwt.SigningMethod,
	) string {
		t.Helper()

		token := jwt.NewWithClaims(method, jwt.RegisteredClaims{
			Subject:   subject,
			Issuer:    issuer,
			ExpiresAt: jwt.NewNumericDate(expires),
		})

		value, err := token.SignedString([]byte(key))

		if err != nil {
			t.Fatal(err)
		}

		return value
	}

	future := time.Now().Add(time.Hour)

	valid := createToken(
		"42", "fintrack", future,
		secret, jwt.SigningMethodHS256,
	)

	tests := []struct {
		name   string
		path   string
		header string
		want   int
	}{
		{"public ping", "/ping", "", 200},
		{"public ready", "/ready", "", 200},
		{"public register", "/api/auth/register", "", 200},
		{"public login", "/api/auth/login", "", 200},
		{"public swagger", "/swagger", "", 200},
		{"public openapi", "/openapi.json", "", 200},
		{"missing token", "/api/transactions", "", 401},
		{"invalid token", "/api/transactions", "Bearer invalid", 401},
		{"valid token", "/api/transactions", "Bearer " + valid, 200},
		{
			"expired token", "/api/budgets",
			"Bearer " + createToken(
				"42", "fintrack", time.Now().Add(-time.Hour),
				secret, jwt.SigningMethodHS256,
			), 401,
		},
		{
			"wrong signature", "/api/budgets",
			"Bearer " + createToken(
				"42", "fintrack", future,
				"wrong-secret", jwt.SigningMethodHS256,
			), 401,
		},
		{
			"wrong issuer", "/api/budgets",
			"Bearer " + createToken(
				"42", "other", future,
				secret, jwt.SigningMethodHS256,
			), 401,
		},
		{
			"invalid subject", "/api/budgets",
			"Bearer " + createToken(
				"0", "fintrack", future,
				secret, jwt.SigningMethodHS256,
			), 401,
		},
		{
			"wrong algorithm", "/api/budgets",
			"Bearer " + createToken(
				"42", "fintrack", future,
				secret, jwt.SigningMethodHS384,
			), 401,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.name == "valid token" {
					md, ok := metadata.FromOutgoingContext(r.Context())

					if !ok || len(md.Get("user-id")) != 1 ||
						md.Get("user-id")[0] != "42" {
						t.Fatal("user ID was not forwarded")
					}
				}

				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			req.Header.Set("Authorization", tt.header)

			rec := httptest.NewRecorder()
			JWTMiddleware(next, secret).ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Fatalf("got %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
