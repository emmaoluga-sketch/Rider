package vehicle

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sudankdk/rider/shared/db"
)

type VehicleService struct {
	db *db.Queries
}

func NewVehicleService(db *db.Queries) *VehicleService {
	return &VehicleService{db: db}
}

func (s *VehicleService) CreateVehicle(ctx context.Context, arg db.CreateVehicleParams) (db.Vehicle, error) {
	return s.db.CreateVehicle(ctx, arg)
}

func (s *VehicleService) GetVehicleByID(ctx context.Context, id pgtype.UUID) (db.Vehicle, error) {
	return s.db.GetVehicleByID(ctx, id)
}

func (s *VehicleService) GetVehicleByPlateNumber(ctx context.Context, plate string) (db.Vehicle, error) {
	return s.db.GetVehicleByPlateNumber(ctx, plate)
}

func (s *VehicleService) GetVehiclesByDriverID(ctx context.Context, driverID pgtype.UUID) ([]db.Vehicle, error) {
	return s.db.GetVehiclesByDriverID(ctx, driverID)
}

func (s *VehicleService) GetActiveVehiclesByDriverID(ctx context.Context, driverID pgtype.UUID) ([]db.Vehicle, error) {
	return s.db.GetActiveVehiclesByDriverID(ctx, driverID)
}

func (s *VehicleService) UpdateVehicle(ctx context.Context, arg db.UpdateVehicleParams) (db.Vehicle, error) {
	return s.db.UpdateVehicle(ctx, arg)
}

func (s *VehicleService) UpdateVehicleStatus(ctx context.Context, arg db.UpdateVehicleStatusParams) (db.Vehicle, error) {
	return s.db.UpdateVehicleStatus(ctx, arg)
}

func (s *VehicleService) DeleteVehicle(ctx context.Context, id pgtype.UUID) error {
	return s.db.DeleteVehicle(ctx, id)
}
