package handler

import (
	"net/http"

	"github.com/jonioliveira/go-energy-monitor/internal/domain"
	"github.com/jonioliveira/go-energy-monitor/internal/dto"
	"github.com/jonioliveira/go-energy-monitor/internal/service"
	"github.com/jonioliveira/go-energy-monitor/internal/util"
)

// AuthHandler handles authentication requests
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Register handles user registration
// POST /api/auth/register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := util.DecodeJSON(r, &req); err != nil {
		util.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Register user
	user, err := h.authService.Register(r.Context(), req.Email, req.Password, domain.RoleUser)
	if err != nil {
		switch err {
		case domain.ErrEmailExists:
			util.RespondError(w, http.StatusConflict, "email already exists")
		case domain.ErrInvalidEmail, domain.ErrInvalidPassword:
			util.RespondError(w, http.StatusBadRequest, err.Error())
		default:
			util.RespondError(w, http.StatusInternalServerError, "failed to register user")
		}
		return
	}

	// Auto-login after registration
	tokens, _, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		util.RespondError(w, http.StatusInternalServerError, "registration successful but login failed")
		return
	}

	response := dto.AuthResponse{
		User: &dto.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			Role:      user.Role,
			CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    900, // 15 minutes in seconds
	}

	util.RespondJSON(w, http.StatusCreated, response)
}

// Login handles user login
// POST /api/auth/login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := util.DecodeJSON(r, &req); err != nil {
		util.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Authenticate user
	tokens, user, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if err == domain.ErrInvalidCredentials {
			util.RespondError(w, http.StatusUnauthorized, "invalid email or password")
		} else {
			util.RespondError(w, http.StatusInternalServerError, "login failed")
		}
		return
	}

	response := dto.AuthResponse{
		User: &dto.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			Role:      user.Role,
			CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		},
		AccessToken:  tokens.AccessToken,
		RefreshToken: tokens.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    900, // 15 minutes
	}

	util.RespondJSON(w, http.StatusOK, response)
}

// RefreshToken handles token refresh
// POST /api/auth/refresh
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req dto.RefreshTokenRequest
	if err := util.DecodeJSON(r, &req); err != nil {
		util.RespondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	tokens, err := h.authService.RefreshToken(r.Context(), req.RefreshToken)
	if err != nil {
		util.RespondError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}

	response := map[string]interface{}{
		"access_token":  tokens.AccessToken,
		"refresh_token": tokens.RefreshToken,
		"token_type":    "Bearer",
		"expires_in":    900,
	}

	util.RespondJSON(w, http.StatusOK, response)
}

// Me returns the current user's information
// GET /api/auth/me
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value("user").(*domain.User)
	if !ok {
		util.RespondError(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	response := dto.UserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Role:      user.Role,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	util.RespondJSON(w, http.StatusOK, response)
}
