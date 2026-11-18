package usecase

import (
	"context"
	"errors"
	"strings"

	"database/sql"

	"golang.org/x/crypto/bcrypt"

	"applicationDesignTest/internal/domain"
)

type userRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id int64) (*domain.User, error)
}

type UserUseCase struct {
	userRepo userRepository
}

func NewUserUseCase(repo userRepository) *UserUseCase {
	return &UserUseCase{
		userRepo: repo,
	}
}

type RegisterInput struct {
	Email    string
	Password string
}

func (uc *UserUseCase) Register(
	ctx context.Context,
	input RegisterInput,
) (*domain.User, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))

	if email == "" || !strings.Contains(email, "@") {
		return nil, errors.New("invalid email")
	}

	if len(input.Password) < 8 {
		return nil, errors.New("password must be at least 8 characters")
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:        email,
		PasswordHash: string(passwordHash),
		Role:         domain.RoleUser,
		IsActive:     true,
	}

	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

type LoginInput struct {
	Email    string
	Password string
}

func (uc *UserUseCase) Login(
	ctx context.Context,
	input LoginInput,
) (*domain.User, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))

	user, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("invalid email or password")
		}
		return nil, err
	}

	if !user.IsActive {
		return nil, errors.New("user account is blocked")
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(input.Password),
	)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	return user, nil
}

func (uc *UserUseCase) GetActiveUser(
	ctx context.Context,
	userID int64,
) (*domain.User, error) {
	if userID <= 0 {
		return nil, errors.New("invalid user ID")
	}

	user, err := uc.userRepo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if !user.IsActive {
		return nil, errors.New("user account is blocked")
	}

	return user, nil
}
