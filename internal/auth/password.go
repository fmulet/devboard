// Package auth provides authentication utilities, including password hashing and validation.
package auth

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strings"

	"golang.org/x/crypto/argon2"
)

// ErrInvalidPasswordHash is returned when a password hash is invalid.
var ErrInvalidPasswordHash = errors.New("invalid password hash")

// ErrPasswordMismatch is returned when a password does not match the hash.
var ErrPasswordMismatch = errors.New("password mismatch")

type argon2Params struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
	saltLength  uint32
	keyLength   uint32
}

var defaultArgon2Params = argon2Params{
	memory:      64 * 1024,
	iterations:  3,
	parallelism: 2,
	saltLength:  16,
	keyLength:   32,
}

// HashPassword hashes a password using Argon2id and returns the encoded hash.
func HashPassword(password string) (string, error) {
	salt := make([]byte, defaultArgon2Params.saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed to generate salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		defaultArgon2Params.iterations,
		defaultArgon2Params.memory,
		defaultArgon2Params.parallelism,
		defaultArgon2Params.keyLength,
	)

	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	encoded := fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		defaultArgon2Params.memory,
		defaultArgon2Params.iterations,
		defaultArgon2Params.parallelism,
		b64Salt,
		b64Hash,
	)
	return encoded, nil
}

// VerifyPassword verifies a password against an encoded hash using Argon2id.
func VerifyPassword(password, encodedHash string) error {
	params, salt, hash, err := parseHash(encodedHash)
	if err != nil {
		return fmt.Errorf("failed to parse hash: %w", err)
	}

	hash2 := argon2.IDKey(
		[]byte(password),
		salt,
		params.iterations,
		params.memory,
		params.parallelism,
		params.keyLength,
	)

	if subtle.ConstantTimeCompare(hash, hash2) != 1 {
		return ErrInvalidPasswordHash
	}
	return nil
}

func parseHash(encodedHash string) (*argon2Params, []byte, []byte, error) {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return nil, nil, nil, ErrInvalidPasswordHash
	}

	if parts[1] != "argon2id" {
		return nil, nil, nil, ErrInvalidPasswordHash
	}

	var version int
	_, err := fmt.Sscanf(parts[2], "v=%d", &version)
	if err != nil {
		return nil, nil, nil, ErrInvalidPasswordHash
	}
	if version != argon2.Version {
		return nil, nil, nil, ErrInvalidPasswordHash
	}

	params := &argon2Params{}
	_, err = fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &params.memory, &params.iterations, &params.parallelism)
	if err != nil {
		return nil, nil, nil, ErrInvalidPasswordHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return nil, nil, nil, ErrInvalidPasswordHash
	}

	params.saltLength, err = intToUint32(len(salt), "saltLength")
	if err != nil {
		return nil, nil, nil, err
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return nil, nil, nil, ErrInvalidPasswordHash
	}

	params.keyLength, err = intToUint32(len(hash), "keyLength")
	if err != nil {
		return nil, nil, nil, err
	}
	return params, salt, hash, nil
}

func intToUint32(value int, field string) (uint32, error) {
	if value < 0 {
		return 0, fmt.Errorf("invalid %s: %d", field, value)
	}

	if uint64(value) > uint64(math.MaxUint32) {
		return 0, fmt.Errorf("invalid %s: %d", field, value)
	}
	return uint32(value), nil
}
