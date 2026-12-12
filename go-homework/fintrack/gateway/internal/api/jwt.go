package api

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc/metadata"
)

func JWTMiddleware(
	next http.Handler,
	secret string,
) http.Handler {
	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		switch r.URL.Path {
		case "/ping", "/ready", "/swagger", "/openapi.json",
			"/api/auth/register", "/api/auth/login":
			next.ServeHTTP(w, r)
			return
		}

		parts := strings.Fields(r.Header.Get("Authorization"))

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {
			writeError(w, http.StatusUnauthorized, "JWT required")
			return
		}

		claims := &jwt.RegisteredClaims{}

		token, err := jwt.ParseWithClaims(
			parts[1],
			claims,
			func(token *jwt.Token) (interface{}, error) {
				return []byte(secret), nil
			},
			jwt.WithValidMethods([]string{"HS256"}),
			jwt.WithIssuer("fintrack"),
			jwt.WithExpirationRequired(),
		)

		if err != nil || !token.Valid {
			writeError(w, http.StatusUnauthorized, "invalid JWT")
			return
		}

		userID, err := strconv.ParseInt(claims.Subject, 10, 64)

		if err != nil || userID <= 0 {
			writeError(w, http.StatusUnauthorized, "invalid user ID")
			return
		}

		ctx := metadata.NewOutgoingContext(
			r.Context(),
			metadata.Pairs("user-id", strconv.FormatInt(userID, 10)),
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
