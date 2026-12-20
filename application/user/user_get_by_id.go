package user

import (
	"context"
	"errors"
	"fmt"

	"better-arch/domain/entity"
)

var ErrUserNotFound = errors.New("user not found")

type (
	UserGetByIDResponse struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Email    string `json:"email"`
	}

	UserGetByIDUseCase interface {
		GetUserByID(ctx context.Context, id string) (UserGetByIDResponse, error)
	}

	UserGetByIDRepository interface {
		GetUserByID(ctx context.Context, id string) (entity.User, error)
	}

	UserGetByIDImpl struct {
		repo UserGetByIDRepository
	}
)

func UserGetByIDProvider(repo UserGetByIDRepository) UserGetByIDUseCase {
	return NewUserGetByID(repo)
}

func NewUserGetByID(repo UserGetByIDRepository) *UserGetByIDImpl {
	return &UserGetByIDImpl{
		repo: repo,
	}
}

func (i *UserGetByIDImpl) GetUserByID(ctx context.Context, id string) (UserGetByIDResponse, error) {
	user, err := i.repo.GetUserByID(ctx, id)
	if err != nil {
		return UserGetByIDResponse{}, fmt.Errorf("get user by id: %w", err)
	}

	return UserGetByIDResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}, nil
}
