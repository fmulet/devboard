package domain

import "time"

// User represents a user in the system.
type User struct {
	ID           string
	Email        string
	Name         string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewUser creates a new User with the given email, name, and password hash.
func NewUser(email, name, passwordHash string) *User {

	now := time.Now()
	return &User{
		Email:        email,
		Name:         name,
		PasswordHash: passwordHash,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// IsValid returns true if the user is valid.
func (user *User) IsValid() bool {
	return user.Email != "" && user.Name != ""
}
