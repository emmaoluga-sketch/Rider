package driver

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/sudankdk/rider/shared/db"
	"github.com/sudankdk/rider/shared/middleware"
)

type DriverService struct {
	db          *db.Queries
	redisClient *redis.Client
	pool        *pgxpool.Pool
}

func NewDriverService(db *db.Queries, redisClient *redis.Client, pool *pgxpool.Pool) *DriverService {
	return &DriverService{db: db, redisClient: redisClient, pool: pool}
}

func (s *DriverService) driverProfileByContext(ctx context.Context) (db.DriverProfile, error) {
	userID, err := middleware.UserIDFromContext(ctx)
	if err != nil {
		return db.DriverProfile{}, err
	}

	return s.db.GetDriverByUserID(ctx, userID)
}
func normalizeDriverStatus(status string) string {
	switch status {
	case "AVAILABLE", "available", "active":
		return "AVAILABLE"
	case "ON_TRIP", "on_trip":
		return "ON_TRIP"
	case "OFFLINE", "offline", "inactive", "suspended", "":
		return "OFFLINE"
	default:
		return "OFFLINE"
	}
}

func (s *DriverService) CreateDriverProfile(ctx context.Context, dto DriverProfileDTO) (db.DriverProfile, error) {
	if dto.ProfilePicture == "" {
		dto.ProfilePicture = ".../local/profiles/pp.jpg"
	}

	userID, err := middleware.UserIDFromContext(ctx)
	if err != nil {
		return db.DriverProfile{}, err
	}

	arg := db.CreateDriverProfileParams{
		UserID:         userID,
		FullName:       dto.FullName,
		ProfilePicture: pgtype.Text{String: dto.ProfilePicture},
		LicenseNumber:  dto.LicenseNumber,
		CitizenshipID:  pgtype.Text{String: dto.CitizenshipID, Valid: dto.CitizenshipID != ""},
		Status:         normalizeDriverStatus(dto.Status),
	}
	return s.db.CreateDriverProfile(ctx, arg)
}

func (s *DriverService) UpdateDriverLocation(ctx context.Context, lat, lng float64) error {
	driverProfile, err := s.driverProfileByContext(ctx)
	if err != nil {
		return err
	}
	fmt.Printf("Updating location for driver %s to lat: %f, lng: %f\n", driverProfile.ID.String(), lat, lng)

	err = s.redisClient.GeoAdd(ctx, "drivers:locations", &redis.GeoLocation{
		Name:      driverProfile.ID.String(),
		Longitude: lng,
		Latitude:  lat,
	}).Err()
	if err != nil {
		return err
	}

	return nil

}

func (s *DriverService) GetNearbyDrivers(ctx context.Context, lng, lat float64, radius float64) ([]redis.GeoLocation, error) {
	return s.redisClient.GeoSearchLocation(ctx, "drivers:locations", &redis.GeoSearchLocationQuery{
		GeoSearchQuery: redis.GeoSearchQuery{
			Longitude:  lng,
			Latitude:   lat,
			Radius:     radius,
			RadiusUnit: "km",
			Count:      10,
			Sort:       "ASC",
		},
		WithCoord: true,
		WithDist:  true,
	}).Result()
}

func (s *DriverService) AcceptRide(ctx context.Context, rideID string) error {
	driverId, err := middleware.UserIDFromContext(ctx)
	if err != nil {
		return fmt.Errorf("failed to get driver id from context: %w", err)
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	qtx := s.db.WithTx(tx)
	ride, err := qtx.GetRideByID(ctx, pgtype.UUID{Bytes: uuid.MustParse(rideID), Valid: true})
	if err != nil {
		return fmt.Errorf("failed to fetch ride details: %w", err)
	}

	if ride.Status != db.RideStatusSearching {
		return fmt.Errorf("ride is not in a state to be accepted")
	}

	_, err = qtx.AssignDriverToRide(ctx, db.AssignDriverToRideParams{
		ID:       pgtype.UUID{Bytes: uuid.MustParse(rideID), Valid: true},
		DriverID: driverId,
	})
	if err != nil {
		return fmt.Errorf("failed to assign driver to ride: %w", err)
	}
	_, err = qtx.UpdateRideStatus(ctx, db.UpdateRideStatusParams{
		ID:      pgtype.UUID{Bytes: uuid.MustParse(rideID), Valid: true},
		Column2: db.RideStatusAccepted,
	})
	if err != nil {
		return fmt.Errorf("failed to update ride status: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func (s *DriverService) UpdateDriverProfile(ctx context.Context, dto DriverProfileDTO) (db.DriverProfile, error) {
	profile, err := s.driverProfileByContext(ctx)
	if err != nil {
		return db.DriverProfile{}, err
	}

	return s.db.UpdateDriverProfile(ctx, db.UpdateDriverProfileParams{
		ID:             profile.ID,
		FullName:       dto.FullName,
		ProfilePicture: pgtype.Text{String: dto.ProfilePicture, Valid: dto.ProfilePicture != ""},
		CitizenshipID:  pgtype.Text{String: dto.CitizenshipID, Valid: dto.CitizenshipID != ""},
		IsVerified:     pgtype.Bool{Bool: false, Valid: false},
		Status:         normalizeDriverStatus(dto.Status),
		CurrentLat:     pgtype.Float8{Float64: profile.CurrentLat.Float64, Valid: profile.CurrentLat.Valid},
		CurrentLng:     pgtype.Float8{Float64: profile.CurrentLng.Float64, Valid: profile.CurrentLng.Valid},
		Rating:         pgtype.Float8{Float64: profile.Rating.Float64, Valid: profile.Rating.Valid},
		TotalRides:     pgtype.Int4{Int32: profile.TotalRides.Int32, Valid: profile.TotalRides.Valid},
	})
}

func (s *DriverService) UpdateDriverStatus(ctx context.Context, status string) (db.DriverProfile, error) {
	profile, err := s.driverProfileByContext(ctx)
	if err != nil {
		return db.DriverProfile{}, err
	}
	return s.db.UpdateDriverStatus(ctx, db.UpdateDriverStatusParams{
		ID:     profile.ID,
		Status: normalizeDriverStatus(status),
	})
}
