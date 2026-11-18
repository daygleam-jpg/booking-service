package http

import (
	"net/http"

	"applicationDesignTest/internal/domain"
)

// RequireAdmin проверяет, что авторизованный
// пользователь имеет роль admin.
//
// Использовать только после RequireAuth.
func (m *AuthMiddleware) RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Получаем ID пользователя из контекста.
		userID, ok := UserIDFromContext(r.Context())
		if !ok || userID <= 0 {
			http.Error(
				w,
				"Unauthorized",
				http.StatusUnauthorized,
			)
			return
		}

		// Получаем актуальные данные пользователя из БД.
		user, err := m.users.GetActiveUser(r.Context(), userID)
		if err != nil {
			http.Error(
				w,
				"Failed to verify user",
				http.StatusInternalServerError,
			)
			return
		}

		// Проверяем роль администратора.
		if user.Role != domain.RoleAdmin {
			http.Error(
				w,
				"Admin access required",
				http.StatusForbidden,
			)
			return
		}

		// Пользователь — активный администратор.
		next.ServeHTTP(w, r)
	})
}
