-- +goose Up

CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE rider_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID UNIQUE NOT NULL
        REFERENCES users(id)
        ON DELETE CASCADE,

    full_name VARCHAR(100) NOT NULL,
    profile_picture TEXT,

    rating DOUBLE PRECISION DEFAULT 5.0,

    emergency_contact VARCHAR(20),

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE driver_profiles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID UNIQUE NOT NULL
        REFERENCES users(id)
        ON DELETE CASCADE,

    full_name VARCHAR(100) NOT NULL,
    profile_picture TEXT,

    license_number VARCHAR(100) UNIQUE NOT NULL,
    citizenship_id VARCHAR(100),

    is_verified BOOLEAN DEFAULT FALSE,

    status VARCHAR(20) NOT NULL DEFAULT 'OFFLINE',

    current_lat DOUBLE PRECISION,
    current_lng DOUBLE PRECISION,

    rating DOUBLE PRECISION DEFAULT 5.0,
    total_rides INT DEFAULT 0,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CHECK (
        status IN (
            'OFFLINE',
            'AVAILABLE',
            'ON_TRIP'
        )
    ),

    CHECK (
        current_lat IS NULL
        OR current_lat BETWEEN -90 AND 90
    ),

    CHECK (
        current_lng IS NULL
        OR current_lng BETWEEN -180 AND 180
    )
);

CREATE TABLE vehicles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    driver_id UUID NOT NULL
        REFERENCES driver_profiles(id)
        ON DELETE CASCADE,

    vehicle_type VARCHAR(20) NOT NULL,

    brand VARCHAR(50),
    model VARCHAR(50),
    color VARCHAR(50),

    plate_number VARCHAR(30) UNIQUE NOT NULL,

    is_active BOOLEAN DEFAULT TRUE,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

    CHECK (
        vehicle_type IN (
            'BIKE',
            'CAR',
            'SUV'
        )
    )
);

CREATE INDEX idx_driver_status
ON driver_profiles(status);

CREATE INDEX idx_vehicle_driver
ON vehicles(driver_id);

-- +goose Down

DROP TABLE IF EXISTS vehicles;
DROP TABLE IF EXISTS driver_profiles;
DROP TABLE IF EXISTS rider_profiles;