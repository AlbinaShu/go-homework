package api

import (
	"encoding/json"
	"net/http"

	"go-homework/fintrack/gateway/internal/client"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AuthHandler struct {
	service *client.AuthClient
}

type credentials struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

func NewAuthHandler(service *client.AuthClient) *AuthHandler {
	return &AuthHandler{service: service}
}

func (h *AuthHandler) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handle(w, r, true)
}

func (h *AuthHandler) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	h.handle(w, r, false)
}

func (h *AuthHandler) handle(
	w http.ResponseWriter,
	r *http.Request,
	register bool,
) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	var req credentials

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	var result client.AuthResult
	var err error

	if register {
		result, err = h.service.Register(
			r.Context(), req.Login, req.Password,
		)
	} else {
		result, err = h.service.Login(
			r.Context(), req.Login, req.Password,
		)
	}

	if err != nil {
		switch status.Code(err) {
		case codes.InvalidArgument:
			writeError(w, http.StatusBadRequest, status.Convert(err).Message())
		case codes.AlreadyExists:
			writeError(w, http.StatusConflict, "user already exists")
		case codes.Unauthenticated:
			writeError(w, http.StatusUnauthorized, "invalid login or password")
		default:
			writeServiceError(w, r, err)
		}
		return
	}

	w.Header().Set("Cache-Control", "no-store")

	if register {
		writeJSON(w, http.StatusCreated, result)
		return
	}

	writeJSON(w, http.StatusOK, result)
}
