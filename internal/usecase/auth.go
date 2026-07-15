package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/AlanDanielGP/wind-orders-api/internal/domain"
	"github.com/google/uuid"
)

type AuthResult struct {
	User      domain.User
	Token     string
	ExpiresAt time.Time
}

type AuthUseCase struct {
	users  domain.UserRepository
	hasher domain.PasswordHasher
	tokens domain.TokenService
	now    func() time.Time
}

func NewAuthUseCase(
	users domain.UserRepository,
	hasher domain.PasswordHasher,
	tokens domain.TokenService,
	now func() time.Time,
) *AuthUseCase {
	if now == nil {
		now = time.Now
	}
	return &AuthUseCase{users: users, hasher: hasher, tokens: tokens, now: now}
}

func (uc *AuthUseCase) Register(ctx context.Context, email, password string) (*AuthResult, error) {
	normalizedEmail, err := domain.NormalizeEmail(email)
	if err != nil {
		return nil, err
	}
	if err := domain.ValidatePassword(password); err != nil {
		return nil, err
	}

	_, err = uc.users.FindByEmail(ctx, normalizedEmail)
	switch {
	case err == nil:
		return nil, domain.ErrEmailAlreadyExists
	case !errors.Is(err, domain.ErrUserNotFound):
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	hash, err := uc.hasher.Hash(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := domain.User{
		ID:           uuid.New(),
		Email:        normalizedEmail,
		PasswordHash: hash,
		CreatedAt:    uc.now().UTC(),
	}
	if err := uc.users.Create(ctx, user); err != nil {
		if errors.Is(err, domain.ErrEmailAlreadyExists) {
			return nil, domain.ErrEmailAlreadyExists
		}
		return nil, fmt.Errorf("create user: %w", err)
	}

	return uc.issueToken(user)
}

func (uc *AuthUseCase) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	normalizedEmail, err := domain.NormalizeEmail(email)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	if password == "" {
		return nil, domain.ErrInvalidCredentials
	}

	user, err := uc.users.FindByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, fmt.Errorf("find user by email: %w", err)
	}
	if err := uc.hasher.Compare(user.PasswordHash, password); err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	return uc.issueToken(*user)
}

func (uc *AuthUseCase) issueToken(user domain.User) (*AuthResult, error) {
	token, expiresAt, err := uc.tokens.Issue(user.ID)
	if err != nil {
		return nil, fmt.Errorf("issue token: %w", err)
	}
	return &AuthResult{User: user, Token: token, ExpiresAt: expiresAt.UTC()}, nil
}
