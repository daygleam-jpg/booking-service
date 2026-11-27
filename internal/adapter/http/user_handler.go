package http

import (
	"context"
	"encoding/json"
	"net/http"

	"applicationDesignTest/internal/domain"
	"applicationDesignTest/internal/usecase"
)

type userUseCase interface {
	Register(
		ctx context.Context,
		input usecase.RegisterInput,
	) (*domain.User, error)

	Login(
		ctx context.Context,
		input usecase.LoginInput,
	) (*domain.User, error)
}

type UserHandler struct {
	users  userUseCase
	tokens *TokenService
}

func NewUserHandler(
	users userUseCase,
	tokens *TokenService,
) *UserHandler {
	return &UserHandler{
		users:  users,
		tokens: tokens,
	}
}

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UserResponse struct {
	ID    int64           `json:"id"`
	Email string          `json:"email"`
	Role  domain.UserRole `json:"role"`
}

type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}

func toUserResponse(user *domain.User) UserResponse {
	return UserResponse{
		ID:    user.ID,
		Email: user.Email,
		Role:  user.Role,
	}
}

func (h *UserHandler) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request AuthRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := h.users.Register(
		r.Context(),
		usecase.RegisterInput{
			Email:    request.Email,
			Password: request.Password,
		},
	)
	if err != nil {
		http.Error(w, "registration failed", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	_ = json.NewEncoder(w).Encode(toUserResponse(user))
}

func (h *UserHandler) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request AuthRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	user, err := h.users.Login(
		r.Context(),
		usecase.LoginInput{
			Email:    request.Email,
			Password: request.Password,
		},
	)
	if err != nil {
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}

	token, err := h.tokens.Generate(user.ID)
	if err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	_ = json.NewEncoder(w).Encode(LoginResponse{
		Token: token,
		User:  toUserResponse(user),
	})
}
