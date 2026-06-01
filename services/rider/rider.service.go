package rider

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/redis/go-redis/v9"
	"github.com/sudankdk/rider/services/ride"
	"github.com/sudankdk/rider/shared/db"
	"github.com/sudankdk/rider/shared/middleware"
)

type RiderService struct {
	db          *db.Queries
	redisClient *redis.Client
	ride        RideService
}

// RideService defines the minimal interface RiderService needs from the ride package.
type RideService interface {
	CreateRide(ctx context.Context, dto ride.RideDTO) (db.Ride, error)
}

func NewRiderService(db *db.Queries, redisClient *redis.Client, rideSvc RideService) *RiderService {
	return &RiderService{db: db, redisClient: redisClient, ride: rideSvc}
}

func (s *RiderService) CreateRiderProfile(ctx context.Context, dto RiderProfileDTO) (db.RiderProfile, error) {
	if dto.ProfilePicture == "" {
		dto.ProfilePicture = ".../local/profiles/pp.jpg"
	}
	userID, err := middleware.UserIDFromContext(ctx)
	if err != nil {
		return db.RiderProfile{}, err
	}

	return s.db.CreateRiderProfile(ctx, db.CreateRiderProfileParams{
		UserID:           userID,
		FullName:         dto.Name,
		ProfilePicture:   pgtype.Text{String: dto.ProfilePicture, Valid: true},
		EmergencyContact: pgtype.Text{String: dto.EmergencyContact, Valid: true},
	})
}

func (s *RiderService) UpdateRiderProfile(ctx context.Context, dto RiderProfileDTO) (db.RiderProfile, error) {
	userID, err := middleware.UserIDFromContext(ctx)
	if err != nil {
		return db.RiderProfile{}, err
	}
	// fetch existing profile
	profile, err := s.db.GetRiderByUserID(ctx, userID)
	if err != nil {
		return db.RiderProfile{}, err
	}

	return s.db.UpdateRiderProfile(ctx, db.UpdateRiderProfileParams{
		ID:               profile.ID,
		FullName:         dto.Name,
		ProfilePicture:   pgtype.Text{String: dto.ProfilePicture, Valid: dto.ProfilePicture != ""},
		EmergencyContact: pgtype.Text{String: dto.EmergencyContact, Valid: dto.EmergencyContact != ""},
		Rating:           pgtype.Float8{Float64: 0, Valid: false},
	})
}

func (s *RiderService) UpdateRiderRating(ctx context.Context, rating float64) (db.RiderProfile, error) {
	userID, err := middleware.UserIDFromContext(ctx)
	if err != nil {
		return db.RiderProfile{}, err
	}
	profile, err := s.db.GetRiderByUserID(ctx, userID)
	if err != nil {
		return db.RiderProfile{}, err
	}
	return s.db.UpdateRiderRating(ctx, db.UpdateRiderRatingParams{
		ID:     profile.ID,
		Rating: pgtype.Float8{Float64: rating, Valid: true},
	})
}

func (s *RiderService) RequestRide(ctx context.Context, dto RideRequestDTO) error {
	riderID, err := middleware.UserIDFromContext(ctx)
	if err != nil {
		return err
	}
	// delegate ride creation to the ride service to avoid duplicating DB logic
	rideDTO := ride.RideDTO{
		RiderID: riderID.String(),
		RideRequestDTO: ride.RideRequestDTO{
			PickupLocation: ride.PickupLocation{
				Latitude:  dto.PickupLocation.Latitude,
				Longitude: dto.PickupLocation.Longitude,
			},
			DropoffLocation: ride.DropoffLocation{
				Latitude:  dto.DropoffLocation.Latitude,
				Longitude: dto.DropoffLocation.Longitude,
			},
		},
		EstimatedFare: 0,
	}

	createdRide, err := s.ride.CreateRide(ctx, rideDTO)
	if err != nil {
		return errors.New("failed to create ride request: " + err.Error())
	}
	rideKey := "ride:" + createdRide.ID.String()

	err = s.redisClient.GeoAdd(ctx, "ride:pickup", &redis.GeoLocation{
		Name:      createdRide.ID.String(),
		Latitude:  dto.PickupLocation.Latitude,
		Longitude: dto.PickupLocation.Longitude,
	}).Err()
	if err != nil {
		return err
	}

	err = s.redisClient.HSet(ctx, rideKey, map[string]interface{}{
		"rider_id": riderID.String(),
		"status":   "searching",
	}).Err()
	if err != nil {
		return err
	}

	s.redisClient.Expire(ctx, rideKey, 5*time.Minute)

	payload, _ := json.Marshal(map[string]interface{}{
		"ride_id": createdRide.ID.String(),
	})

	return s.redisClient.XAdd(
		ctx,
		&redis.XAddArgs{
			Stream: "ride_requests",
			Values: map[string]interface{}{
				"data": string(payload),
			},
		},
	).Err()
}
