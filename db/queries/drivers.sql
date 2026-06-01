-- name: CreateDriverProfile :one
INSERT INTO driver_profiles (
    user_id,
    full_name,
    profile_picture,
    license_number,
    citizenship_id,
    status
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetDriverByUserID :one
SELECT *
FROM driver_profiles
WHERE user_id = $1
LIMIT 1;

-- name: GetDriverByID :one
SELECT *
FROM driver_profiles
WHERE id = $1
LIMIT 1;

-- name: GetDriverByLicenseNumber :one
SELECT *
FROM driver_profiles
WHERE license_number = $1
LIMIT 1;

-- name: UpdateDriverProfile :one
UPDATE driver_profiles
SET
    full_name = $2,
    profile_picture = $3,
    citizenship_id = $4,
    is_verified = $5,
    status = $6,
    current_lat = $7,
    current_lng = $8,
    rating = $9,
    total_rides = $10,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateDriverStatus :one
UPDATE driver_profiles
SET
    status = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateDriverLocation :one
UPDATE driver_profiles
SET
    current_lat = $2,
    current_lng = $3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: GetAvailableDrivers :many
SELECT *
FROM driver_profiles
WHERE status = 'AVAILABLE'
ORDER BY updated_at DESC;

-- name: GetDriversByStatus :many
SELECT *
FROM driver_profiles
WHERE status = $1
ORDER BY updated_at DESC;

-- name: DeleteDriverProfile :exec
DELETE FROM driver_profiles
WHERE id = $1;
