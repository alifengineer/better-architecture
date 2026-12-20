package user

import (
	"context"

	"better-arch/domain/entity"
)

type (
	UserCreateRequest struct {
		Username string `json:"username" validate:"required"`
		Email    string `json:"email" validate:"required,email"`
		Password string `json:"password" validate:"required,min=8"`
	}

	UserCreateResponse struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		Email    string `json:"email"`
	}

	UserCreateUseCase interface {
		CreateUser(ctx context.Context, input UserCreateRequest) (UserCreateResponse, error)
	}

	UserCreateRepository interface {
		CreateUser(ctx context.Context, user entity.User) error
	}

	EmailMsg struct {
		To      string
		Subject string
		Body    string
	}

	EmailSender interface {
		SendEmail(EmailMsg) error
	}

	UserCreateImpl struct {
		repo        UserCreateRepository
		emailSender EmailSender
	}
)

func UserCreateProvider(repo UserCreateRepository, emailSender EmailSender) UserCreateUseCase {
	return New(repo, emailSender)
}

func New(repo UserCreateRepository, emailSender EmailSender) *UserCreateImpl {
	return &UserCreateImpl{
		repo:        repo,
		emailSender: emailSender,
	}
}

func (i *UserCreateImpl) CreateUser(ctx context.Context, input UserCreateRequest) (UserCreateResponse, error) {
	// Create user entity
	user := entity.User{
		Username: input.Username,
		Email:    input.Email,
		Password: hashPassword(input.Password), // Assume hashPassword() hashes the password
	}

	// Send welcome email
	emailMsg := EmailMsg{
		To:      user.Email,
		Subject: "Welcome to Our Service",
		Body:    "Thank you for signing up!",
	}
	if err := i.emailSender.SendEmail(emailMsg); err != nil {
		return UserCreateResponse{}, err
	}

	// Save user to repository
	if err := i.repo.CreateUser(ctx, user); err != nil {
		return UserCreateResponse{}, err
	}

	return UserCreateResponse{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
	}, nil
}

func hashPassword(password string) string {
	// Implement password hashing logic here
	return "hashed-password"
}
