package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/fmulet/devboard/services/identity/internal/auth"
	"github.com/fmulet/devboard/services/identity/internal/domain"
)

type authUserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
}

// AuthTokens holds the authentication tokens for a user.
type AuthTokens struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    time.Duration
}

// AuthUseCase handles the authentication use case.
type AuthUseCase struct {
	userRepo             authUserRepository
	jwtManager           *auth.JWTManager
	tokenStore           *auth.TokenStore
	refreshTokenDuration time.Duration
}

// NewAuthUseCase creates a new AuthUseCase.
func NewAuthUseCase(userRepo authUserRepository, jwtManager *auth.JWTManager, tokenStore *auth.TokenStore, refreshTokenDuration time.Duration) *AuthUseCase {
	return &AuthUseCase{
		userRepo:             userRepo,
		jwtManager:           jwtManager,
		tokenStore:           tokenStore,
		refreshTokenDuration: refreshTokenDuration,
	}
}

// Register registers a new user and returns an AuthTokens pair.
func (a *AuthUseCase) Register(ctx context.Context, email, name, password string) (*AuthTokens, error) {
	hashedPassword, err := auth.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := domain.NewUser(email, name, hashedPassword)
	err = a.userRepo.Create(ctx, user)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	tokens, err := a.generateTokenPair(ctx, user.ID, user.Email, "member")
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return tokens, nil
}

// Login logs in a user and returns an AuthTokens pair.
func (a *AuthUseCase) Login(ctx context.Context, email, password string) (*AuthTokens, error) {
	user, err := a.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, fmt.Errorf("invalid credentials")
		}
		return nil, fmt.Errorf("failed to find user: %w", err)
	}

	if err := auth.VerifyPassword(password, user.PasswordHash); err != nil {
		if errors.Is(err, auth.ErrPasswordMismatch) {
			return nil, fmt.Errorf("invalid credentials")
		}
		return nil, fmt.Errorf("failed to verify password: %w", err)
	}

	tokens, err := a.generateTokenPair(ctx, user.ID, user.Email, "member")
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return tokens, nil
}

// RefreshTokens refreshes the access token using the refresh token.
func (a *AuthUseCase) RefreshTokens(ctx context.Context, refreshToken string) (*AuthTokens, error) {
	refreshClaims, err := a.jwtManager.VerifyToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to verify refresh token: %w", err)
	}

	_, err = a.tokenStore.ValidateRefreshToken(ctx, refreshClaims.UserID)
	if err != nil {
		if errors.Is(err, auth.ErrTokenRevoked) || errors.Is(err, auth.ErrTokenNotFound) {
			return nil, fmt.Errorf("refresh token revoked: %w", err)
		}
		return nil, fmt.Errorf("invalid refresh token: %w", err)
	}

	if err := a.tokenStore.RevokeRefreshToken(ctx, refreshClaims.ID, a.refreshTokenDuration); err != nil {
		return nil, fmt.Errorf("failed to revoke refresh token: %w", err)
	}

	tokens, err := a.generateTokenPair(ctx, refreshClaims.UserID, refreshClaims.Email, refreshClaims.Role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}
	return tokens, nil
}

// Logout revokes the refresh token and generates a new token pair.
func (a *AuthUseCase) Logout(ctx context.Context, refreshToken string) error {
	refreshClaims, err := a.jwtManager.VerifyToken(refreshToken)
	if err != nil {
		return nil
	}

	if err := a.tokenStore.RevokeRefreshToken(ctx, refreshClaims.ID, a.refreshTokenDuration); err != nil {
		return fmt.Errorf("failed to revoke refresh token: %w", err)
	}
	return nil
}

func (a *AuthUseCase) generateTokenPair(ctx context.Context, userID, email, role string) (*AuthTokens, error) {
	accessToken, err := a.jwtManager.GenerateAccessToken(userID, email, role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}
	refreshToken, err := a.jwtManager.GenerateRefreshToken(userID, email, role)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	refreshClaims, err := a.jwtManager.VerifyToken(refreshToken)
	if err != nil {
		return nil, fmt.Errorf("failed to verify refresh token: %w", err)
	}

	if err := a.tokenStore.StoreRefreshToken(
		ctx,
		refreshClaims.UserID,
		userID,
		a.refreshTokenDuration,
	); err != nil {
		return nil, fmt.Errorf("failed to store refresh token: %w", err)
	}

	return &AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    15 * time.Minute,
	}, nil
}
