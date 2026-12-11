package handlers

import (
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/location-telemetry/backend/internal/auth"
	"github.com/location-telemetry/backend/internal/middleware"
	"github.com/location-telemetry/backend/internal/models"
	"github.com/location-telemetry/backend/internal/repository"
)

var usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_.-]{3,32}$`)

type registerRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse is returned by register and login.
type AuthResponse struct {
	Token     string       `json:"token"`
	ExpiresAt time.Time    `json:"expiresAt"`
	User      *models.User `json:"user"`
}

func (req *registerRequest) validate() error {
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if !usernameRe.MatchString(req.Username) {
		return errors.New("username must be 3-32 chars: letters, digits, _ . -")
	}
	if a, err := mail.ParseAddress(req.Email); err != nil || a.Address != req.Email {
		return errors.New("email is invalid")
	}
	if len(req.Password) < 8 || len(req.Password) > 72 { // bcrypt uses at most 72 bytes
		return errors.New("password must be 8-72 characters")
	}
	return nil
}

// Register handles POST /api/auth/register.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := req.validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if h.Users == nil {
		dbUnavailable(w)
		return
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not hash password")
		return
	}
	u := &models.User{Username: req.Username, Email: req.Email, PasswordHash: hash, CreatedAt: time.Now().UTC()}
	switch err := h.Users.Create(r.Context(), u); {
	case errors.Is(err, repository.ErrDuplicate):
		writeError(w, http.StatusConflict, "username or email already registered")
		return
	case err != nil:
		h.Log.Error("create user", "error", err)
		writeError(w, http.StatusInternalServerError, "could not create user")
		return
	}
	h.issue(w, http.StatusCreated, u)
}

// Login handles POST /api/auth/login.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if h.Users == nil {
		dbUnavailable(w)
		return
	}
	u, err := h.Users.FindByEmail(r.Context(), strings.TrimSpace(req.Email))
	// Same message for "no such user" and "wrong password": don't leak which emails exist.
	if err != nil || !auth.CheckPassword(u.PasswordHash, req.Password) {
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			h.Log.Error("find user", "error", err)
		}
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}
	h.issue(w, http.StatusOK, u)
}

// Me handles GET /api/auth/me.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	id, _ := middleware.IdentityFrom(r.Context())
	if h.Users == nil {
		dbUnavailable(w)
		return
	}
	u, err := h.Users.FindByID(r.Context(), id.UserID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (h *Handler) issue(w http.ResponseWriter, status int, u *models.User) {
	token, exp, err := h.Tokens.Issue(u.ID.Hex(), u.Username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not issue token")
		return
	}
	writeJSON(w, status, AuthResponse{Token: token, ExpiresAt: exp, User: u})
}
