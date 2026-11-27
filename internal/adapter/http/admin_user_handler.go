package http

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"applicationDesignTest/internal/domain"
)

type adminUserUseCase interface {
	ListUsers(ctx context.Context) ([]domain.User, error)

	SetUserActive(
		ctx context.Context,
		adminID int64,
		targetUserID int64,
		active bool,
	) error
}

type AdminUserHandler struct {
	users adminUserUseCase
}

func NewAdminUserHandler(
	users adminUserUseCase,
) *AdminUserHandler {
	return &AdminUserHandler{
		users: users,
	}
}

// AdminUserResponse не содержит хеш пароля.
type AdminUserResponse struct {
	ID        int64           `json:"id"`
	Email     string          `json:"email"`
	Role      domain.UserRole `json:"role"`
	IsActive  bool            `json:"is_active"`
	CreatedAt time.Time       `json:"created_at"`
}

type SetUserActiveRequest struct {
	IsActive *bool `json:"is_active"`
}

// GET /admin/users
func (h *AdminUserHandler) ListUsers(
	w http.ResponseWriter,
	r *http.Request,
) {
	if _, ok := UserIDFromContext(r.Context()); !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	users, err := h.users.ListUsers(r.Context())
	if err != nil {
		http.Error(
			w,
			"Internal server error",
			http.StatusInternalServerError,
		)
		return
	}

	response := make([]AdminUserResponse, 0, len(users))

	for _, user := range users {
		response = append(response, AdminUserResponse{
			ID:        user.ID,
			Email:     user.Email,
			Role:      user.Role,
			IsActive:  user.IsActive,
			CreatedAt: user.CreatedAt,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// PATCH /admin/users/{id}/active
func (h *AdminUserHandler) SetActive(
	w http.ResponseWriter,
	r *http.Request,
) {
	// ID администратора из проверенного JWT.
	adminID, ok := UserIDFromContext(r.Context())
	if !ok || adminID <= 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// ID пользователя, которого нужно изменить.
	targetID, err := strconv.ParseInt(
		r.PathValue("id"),
		10,
		64,
	)
	if err != nil || targetID <= 0 {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var request SetUserActiveRequest

	decoder := json.NewDecoder(
		http.MaxBytesReader(w, r.Body, 1024),
	)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Запрещаем второй JSON-объект после первого.
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Поле is_active обязательно.
	if request.IsActive == nil {
		http.Error(
			w,
			"is_active is required",
			http.StatusBadRequest,
		)
		return
	}

	err = h.users.SetUserActive(
		r.Context(),
		adminID,
		targetID,
		*request.IsActive,
	)
	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			http.Error(
				w,
				"User not found",
				http.StatusNotFound,
			)

		case err.Error() == "cannot block your own account":
			http.Error(
				w,
				"Cannot block your own account",
				http.StatusConflict,
			)

		case err.Error() == "invalid user ID":
			http.Error(
				w,
				"Invalid user ID",
				http.StatusBadRequest,
			)

		default:
			http.Error(
				w,
				"Internal server error",
				http.StatusInternalServerError,
			)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
