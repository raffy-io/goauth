-- name: UpsertOAuthUser :one
INSERT INTO users (
    google_id,
    email,
    name,
    picture_url,
    role
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    'user'
)
ON CONFLICT (google_id) DO UPDATE SET
    email = EXCLUDED.email,
    name = EXCLUDED.name,
    picture_url = EXCLUDED.picture_url,
    updated_at = NOW()
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users
WHERE email = $1;

-- name: GetUserByID :one
SELECT * From users
WHERE id = $1;