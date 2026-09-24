-- name: CreateUser :one
INSERT INTO users (email, password_hash, name)
VALUES
    (
    @email,
    @password_hash,
    @name
    )
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users
WHERE id = @id
LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = @email
LIMIT 1;
