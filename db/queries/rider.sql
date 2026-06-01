-- name: CreateRiderProfile :one
INSERT INTO rider_profiles (
    user_id,
    full_name,
    profile_picture,
    emergency_contact
)
VALUES (
    $1,
    $2,
    $3,
    $4
)
RETURNING *;

-- name: GetRiderByUserID :one
SELECT *
FROM rider_profiles
WHERE user_id = $1
LIMIT 1;

-- name: GetRiderByID :one
SELECT *
FROM rider_profiles
WHERE id = $1
LIMIT 1;

-- name: UpdateRiderProfile :one
UPDATE rider_profiles
SET
    full_name = $2,
    profile_picture = $3,
    emergency_contact = $4,
    rating = $5,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateRiderRating :one
UPDATE rider_profiles
SET
    rating = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteRiderProfile :exec
DELETE FROM rider_profiles
WHERE id = $1;
