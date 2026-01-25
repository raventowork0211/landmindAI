-- name: ChangePassword :exec
UPDATE users
    set refresh_token = $2,
        password = $3
WHERE username = $1
RETURNING *;

-- name: RefreshCredential :exec
UPDATE users
   set refresh_token = $2,
        last_login_at = $3,
        active = $4
WHERE username = $1
RETURNING *;

-- name: ClearCredential :exec
UPDATE users
    set refresh_token = $2,
        active = $3
WHERE username = $1;
