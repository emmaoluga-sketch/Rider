-- name: CreateUser :one
INSERT INTO users (
    id,
    email,
    phone_number,
    password,
    role
)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5
)
RETURNING *;


-- name: GetUserByEmail :one
SELECT *
FROM users
WHERE email = $1
LIMIT 1;

-- name: GetUserByPhoneNumber :one
SELECT *
FROM users
WHERE phone_number = $1
LIMIT 1;

-- name: Login :one
SELECT *
FROM users
WHERE email = $1 and password = $2
LIMIT 1;
