-- name: CreateRide :one
INSERT INTO rides (
	rider_id,
	pickup_lat,
	pickup_lng,
	dropoff_lat,
	dropoff_lng,
	estimated_fare
)
VALUES (
	$1, $2, $3, $4, $5, $6
)
RETURNING *;

-- name: GetRideByID :one
SELECT *
FROM rides
WHERE id = $1
LIMIT 1;

-- name: ListRidesByRider :many
SELECT *
FROM rides
WHERE rider_id = $1
ORDER BY requested_at DESC
LIMIT $2
OFFSET $3;

-- name: ListRidesByDriver :many
SELECT *
FROM rides
WHERE driver_id = $1
ORDER BY requested_at DESC
LIMIT $2
OFFSET $3;

-- name: AssignDriverToRide :one
UPDATE rides
SET
	driver_id = $2,
	status = 'accepted',
	accepted_at = COALESCE(accepted_at, NOW()),
	updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateRideStatus :one
UPDATE rides
SET
	status = $2::ride_status,
	accepted_at = CASE WHEN $2::ride_status = 'accepted'::ride_status AND accepted_at IS NULL THEN NOW() ELSE accepted_at END,
	started_at = CASE WHEN $2::ride_status = 'in_progress'::ride_status AND started_at IS NULL THEN NOW() ELSE started_at END,
	completed_at = CASE WHEN $2::ride_status = 'completed'::ride_status AND completed_at IS NULL THEN NOW() ELSE completed_at END,
	cancelled_at = CASE WHEN $2::ride_status = 'cancelled'::ride_status AND cancelled_at IS NULL THEN NOW() ELSE cancelled_at END,
	updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateRideFinalFare :one
UPDATE rides
SET
	final_fare = $2,
	status = COALESCE($3, status),
	updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteRide :exec
DELETE FROM rides
WHERE id = $1;


-- name: ListActiveRides :many
SELECT *
FROM rides
WHERE status IN ('searching', 'accepted', 'in_progress');