-- name: GetUser :one
SELECT * FROM users
WHERE username = $1 LIMIT 1;

-- name: ListUsers :many
SELECT * FROM users;

-- name: CreateUser :one
INSERT INTO users (
    fullname,
    username,
    password,
    email,
    role,
    avatar,
    otp_secret,
    access_token,
    refresh_token,
    create_at,
    update_at
    ) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, NOW(), NOW()
)
RETURNING *;

-- name: UpdateUser :exec
UPDATE users
    set password = $2,
        fullname = $3,
        avatar = $4,
        role = $5,
        email = $6,
        access_token = $7,
        refresh_token = $8,
        active = $9,
        otp_secret = $10,
        update_at = NOW()
WHERE username = $1;

-- name: DeleteUser :exec
DELETE FROM users
WHERE username = $1;
