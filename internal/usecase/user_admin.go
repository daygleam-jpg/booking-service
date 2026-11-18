package usecase

import (
	"context"
	"errors"

	"applicationDesignTest/internal/domain"
)

type adminUserRepository interface {
	ListUsers(ctx context.Context) ([]domain.User, error)

	SetUserActive(
		ctx context.Context,
		userID int64,
		active bool,
	) error
}

type AdminUserUseCase struct {
	userRepo adminUserRepository
}

func NewAdminUserUseCase(
	repo adminUserRepository,
) *AdminUserUseCase {
	return &AdminUserUseCase{
		userRepo: repo,
	}
}

// ListUsers возвращает список пользователей.
func (uc *AdminUserUseCase) ListUsers(
	ctx context.Context,
) ([]domain.User, error) {
	return uc.userRepo.ListUsers(ctx)
}

// SetUserActive блокирует или разблокирует пользователя.
func (uc *AdminUserUseCase) SetUserActive(
	ctx context.Context,
	adminID int64,
	targetUserID int64,
	active bool,
) error {
	if adminID <= 0 || targetUserID <= 0 {
		return errors.New("invalid user ID")
	}

	// Администратор не может заблокировать самого себя.
	if adminID == targetUserID && !active {
		return errors.New("cannot block your own account")
	}

	return uc.userRepo.SetUserActive(
		ctx,
		targetUserID,
		active,
	)
}
