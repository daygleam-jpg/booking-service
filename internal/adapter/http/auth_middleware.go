package http

import (
	"context"
	"net/http"
	"strings"

	"applicationDesignTest/internal/domain"
)

type userIDContextKey struct{}

type activeUserProvider interface {
	GetActiveUser(
		ctx context.Context,
		userID int64,
	) (*domain.User, error)
}

type AuthMiddleware struct {
	tokens *TokenService
	users  activeUserProvider
}

func NewAuthMiddleware(
	tokens *TokenService,
	users activeUserProvider,
) *AuthMiddleware {
	return &AuthMiddleware{
		tokens: tokens,
		users:  users,
	}
}

func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Получаем JWT из заголовка Authorization.
		authHeader := r.Header.Get("Authorization")

		parts := strings.Fields(authHeader)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			http.Error(
				w,
				"authorization required",
				http.StatusUnauthorized,
			)
			return
		}

		// 2. Проверяем подпись и срок действия JWT.
		userID, err := m.tokens.Validate(parts[1])
		if err != nil {
			http.Error(
				w,
				"invalid or expired token",
				http.StatusUnauthorized,
			)
			return
		}

		// 3. Проверяем пользователя в базе данных.
		user, err := m.users.GetActiveUser(r.Context(), userID)
		if err != nil {
			http.Error(
				w,
				"user not found or inactive",
				http.StatusUnauthorized,
			)
			return
		}

		// 4. Сохраняем подтверждённый ID в контексте запроса.
		ctx := context.WithValue(
			r.Context(),
			userIDContextKey{},
			user.ID,
		)

		// 5. Передаём запрос следующему обработчику.
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDContextKey{}).(int64)
	return userID, ok
}
