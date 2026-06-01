package ride

import (
	"context"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
	"github.com/sudankdk/rider/shared/db"
)

type RideService struct {
	db          *db.Queries
	redisClient *redis.Client
}

func NewRideService(db *db.Queries, redisClient *redis.Client) *RideService {
	return &RideService{db: db, redisClient: redisClient}
}

func (s *RideService) CreateRide(ctx context.Context, dto RideDTO) (db.Ride, error) {
	ride, err := s.db.CreateRide(ctx, db.CreateRideParams{
		RiderID:       pgtype.UUID{Bytes: uuid.MustParse(dto.RiderID), Valid: true},
		PickupLat:     dto.RideRequestDTO.PickupLocation.Latitude,
		PickupLng:     dto.RideRequestDTO.PickupLocation.Longitude,
		DropoffLat:    dto.RideRequestDTO.DropoffLocation.Latitude,
		DropoffLng:    dto.RideRequestDTO.DropoffLocation.Longitude,
		EstimatedFare: pgtype.Numeric{Int: big.NewInt(int64(dto.EstimatedFare)), Valid: true},
	})
	return ride, err
}

func (s *RideService) GetActiveRideList(ctx context.Context) ([]db.Ride, error) {
	return s.db.ListActiveRides(ctx)
}

func (s *RideService) GetRideByID(ctx context.Context, rideID string) (db.Ride, error) {
	return s.db.GetRideByID(ctx, pgtype.UUID{Bytes: uuid.MustParse(rideID), Valid: true})
}
