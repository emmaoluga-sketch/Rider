-- +goose Up

CREATE TYPE ride_status AS ENUM (
    'searching',
    'accepted',
    'arrived',
    'in_progress',
    'completed',
    'cancelled'
);

CREATE TABLE rides (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    rider_id UUID NOT NULL,
    driver_id UUID,

    pickup_lat DOUBLE PRECISION NOT NULL,
    pickup_lng DOUBLE PRECISION NOT NULL,

    dropoff_lat DOUBLE PRECISION NOT NULL,
    dropoff_lng DOUBLE PRECISION NOT NULL,

    status ride_status NOT NULL DEFAULT 'searching',

    estimated_fare NUMERIC(10,2),
    final_fare NUMERIC(10,2),

    requested_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    accepted_at TIMESTAMPTZ,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    cancelled_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_rides_rider_id
ON rides(rider_id);

CREATE INDEX idx_rides_driver_id
ON rides(driver_id);

CREATE INDEX idx_rides_status
ON rides(status);

CREATE INDEX idx_rides_requested_at
ON rides(requested_at);

-- +goose Down

DROP TABLE IF EXISTS rides;

DROP TYPE IF EXISTS ride_status;