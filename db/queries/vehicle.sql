-- name: CreateVehicle :one
INSERT INTO vehicles (
    driver_id,
    vehicle_type,
    brand,
    model,
    color,
    plate_number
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

-- name: GetVehicleByID :one
SELECT *
FROM vehicles
WHERE id = $1
LIMIT 1;

-- name: GetVehicleByPlateNumber :one
SELECT *
FROM vehicles
WHERE plate_number = $1
LIMIT 1;

-- name: GetVehiclesByDriverID :many
SELECT *
FROM vehicles
WHERE driver_id = $1
ORDER BY created_at DESC;

-- name: GetActiveVehiclesByDriverID :many
SELECT *
FROM vehicles
WHERE driver_id = $1 AND is_active = TRUE
ORDER BY created_at DESC;

-- name: UpdateVehicle :one
UPDATE vehicles
SET
    vehicle_type = $2,
    brand = $3,
    model = $4,
    color = $5,
    plate_number = $6,
    is_active = $7,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateVehicleStatus :one
UPDATE vehicles
SET
    is_active = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteVehicle :exec
DELETE FROM vehicles
WHERE id = $1;
