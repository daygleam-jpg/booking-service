package postgres

import (
	"context"
	"database/sql"

	"applicationDesignTest/internal/domain"
)

// ListUsers возвращает список зарегистрированных пользователей.
func (r *userRepository) ListUsers(
	ctx context.Context,
) ([]domain.User, error) {
	query := `
		SELECT id, email, role, is_active, created_at
		FROM users
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]domain.User, 0)

	for rows.Next() {
		var user domain.User

		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.Role,
			&user.IsActive,
			&user.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

// SetUserActive блокирует или разблокирует пользователя.
func (r *userRepository) SetUserActive(
	ctx context.Context,
	userID int64,
	active bool,
) error {
	query := `
		UPDATE users
		SET is_active = $2
		WHERE id = $1
	`

	result, err := r.db.ExecContext(
		ctx,
		query,
		userID,
		active,
	)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
