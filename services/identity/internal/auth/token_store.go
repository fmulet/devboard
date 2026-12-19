package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// ErrTokenRevoked is returned when a token is revoked.
var ErrTokenRevoked = errors.New("token revoked")

// ErrTokenNotFound is returned when a token is not found.
var ErrTokenNotFound = errors.New("token not found")

// TokenStore is responsible for storing and validating refresh tokens.
type TokenStore struct {
	redis *redis.Client
}

// NewTokenStore creates a new TokenStore with the given Redis client.
func NewTokenStore(redisClient *redis.Client) *TokenStore {
	return &TokenStore{redis: redisClient}
}

// refreshKey returns the Redis key for the given refresh token.
func refreshKey(token string) string {
	return "refresh:" + token
}

// revokeKey returns the Redis key for the given token revocation.
func revokeKey(token string) string {
	return "revoke:" + token
}

// StoreRefreshToken stores a refresh token in Redis with the given context, token, user ID, and TTL.
func (t *TokenStore) StoreRefreshToken(ctx context.Context, token string, userID string, ttl time.Duration) error {
	err := t.redis.Set(ctx, refreshKey(token), userID, ttl).Err()
	if err != nil {
		return fmt.Errorf("failed to store refresh token: %w", err)
	}
	return nil
}

// ValidateRefreshToken validates a refresh token and returns the associated user ID.
func (t *TokenStore) ValidateRefreshToken(ctx context.Context, token string) (string, error) {
	revoked, err := t.redis.Exists(ctx, revokeKey(token)).Result()
	if err != nil {
		return "", fmt.Errorf("failed to validate refresh token: %w", err)
	}
	if revoked > 0 {
		return "", ErrTokenRevoked
	}
	userID, err := t.redis.Get(ctx, refreshKey(token)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", ErrTokenNotFound
		}
		return "", fmt.Errorf("failed to validate refresh token: %w", err)
	}
	return userID, nil
}

// RevokeRefreshToken revokes a refresh token by setting its revocation key in Redis.
func (t *TokenStore) RevokeRefreshToken(ctx context.Context, token string, ttl time.Duration) error {
	pipe := t.redis.Pipeline()
	pipe.Set(ctx, revokeKey(token), "1", ttl)
	pipe.Del(ctx, refreshKey(token))
	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to revoke refresh token: %w", err)
	}
	return nil
}

// RevokeAllUserTokens revokes all tokens for a given user by deleting all keys containing the user ID.
func (t *TokenStore) RevokeAllUserTokens(ctx context.Context, userID string, ttl time.Duration) error {
	var cursor uint64
	pattern := "refresh:*"
	for {
		keys, nextCursor, err := t.redis.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return fmt.Errorf("failed to revoke all user tokens: %w", err)
		}
		for _, key := range keys {
			storeUserID, err := t.redis.Get(ctx, key).Result()
			if err != nil {
				continue
			}
			if storeUserID != userID {
				tokenID := key[len("refresh:"):]
				_ = t.RevokeRefreshToken(ctx, tokenID, ttl)
			}
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}
