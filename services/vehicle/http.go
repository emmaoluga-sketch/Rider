package vehicle

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/sudankdk/rider/shared/db"
	"github.com/sudankdk/rider/shared/utils"
)

type VehicleHandler struct {
	service *VehicleService
}

func NewVehicleHandler(s *VehicleService) *VehicleHandler {
	return &VehicleHandler{service: s}
}

// CreateVehicleHTTP creates a vehicle for a driver.
// @Summary Create vehicle
// @Tags vehicles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body object{driver_id=string,vehicle_type=string,brand=string,model=string,color=string,plate_number=string} true "Vehicle payload"
// @Success 201 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/vehicles [post]
func (h *VehicleHandler) CreateVehicleHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DriverID    string `json:"driver_id"`
		VehicleType string `json:"vehicle_type"`
		Brand       string `json:"brand"`
		Model       string `json:"model"`
		Color       string `json:"color"`
		PlateNumber string `json:"plate_number"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid payload: "+err.Error())
		return
	}
	vid, err := uuid.Parse(req.DriverID)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid driver_id")
		return
	}
	arg := db.CreateVehicleParams{
		DriverID:    pgtype.UUID{Bytes: vid, Valid: true},
		VehicleType: req.VehicleType,
		Brand:       pgtype.Text{String: req.Brand, Valid: req.Brand != ""},
		Model:       pgtype.Text{String: req.Model, Valid: req.Model != ""},
		Color:       pgtype.Text{String: req.Color, Valid: req.Color != ""},
		PlateNumber: req.PlateNumber,
	}
	v, err := h.service.CreateVehicle(r.Context(), arg)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusCreated, v, "vehicle created")
}

// GetVehicleByIDHTTP gets a vehicle by id.
// @Summary Get vehicle by ID
// @Tags vehicles
// @Produce json
// @Security BearerAuth
// @Param id query string true "Vehicle ID"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/vehicles [get]
func (h *VehicleHandler) GetVehicleByIDHTTP(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		utils.RespondError(w, http.StatusBadRequest, "id is required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	v, err := h.service.GetVehicleByID(r.Context(), pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusOK, v, "vehicle retrieved")
}

// GetVehiclesByDriverHTTP gets vehicles belonging to a driver.
// @Summary Get vehicles by driver
// @Tags vehicles
// @Produce json
// @Security BearerAuth
// @Param driver_id query string true "Driver ID"
// @Success 200 {array} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/vehicles/by-driver [get]
func (h *VehicleHandler) GetVehiclesByDriverHTTP(w http.ResponseWriter, r *http.Request) {
	driverID := r.URL.Query().Get("driver_id")
	if driverID == "" {
		utils.RespondError(w, http.StatusBadRequest, "driver_id is required")
		return
	}
	id, err := uuid.Parse(driverID)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid driver_id")
		return
	}
	vs, err := h.service.GetVehiclesByDriverID(r.Context(), pgtype.UUID{Bytes: id, Valid: true})
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusOK, vs, "vehicles retrieved")
}

// UpdateVehicleHTTP updates a vehicle.
// @Summary Update vehicle
// @Tags vehicles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body object{id=string,vehicle_type=string,brand=string,model=string,color=string,plate_number=string,is_active=bool} true "Vehicle update payload"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/vehicles [put]
func (h *VehicleHandler) UpdateVehicleHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID          string `json:"id"`
		VehicleType string `json:"vehicle_type"`
		Brand       string `json:"brand"`
		Model       string `json:"model"`
		Color       string `json:"color"`
		PlateNumber string `json:"plate_number"`
		IsActive    bool   `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid payload: "+err.Error())
		return
	}
	id, err := uuid.Parse(req.ID)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	arg := db.UpdateVehicleParams{
		ID:          pgtype.UUID{Bytes: id, Valid: true},
		VehicleType: req.VehicleType,
		Brand:       pgtype.Text{String: req.Brand, Valid: req.Brand != ""},
		Model:       pgtype.Text{String: req.Model, Valid: req.Model != ""},
		Color:       pgtype.Text{String: req.Color, Valid: req.Color != ""},
		PlateNumber: req.PlateNumber,
		IsActive:    pgtype.Bool{Bool: req.IsActive, Valid: true},
	}
	v, err := h.service.UpdateVehicle(r.Context(), arg)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusOK, v, "vehicle updated")
}

// UpdateVehicleStatusHTTP updates only the active status of a vehicle.
// @Summary Update vehicle status
// @Tags vehicles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body object{id=string,is_active=bool} true "Vehicle status payload"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/vehicles/status [patch]
func (h *VehicleHandler) UpdateVehicleStatusHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID       string `json:"id"`
		IsActive bool   `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid payload: "+err.Error())
		return
	}
	id, err := uuid.Parse(req.ID)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	arg := db.UpdateVehicleStatusParams{
		ID:       pgtype.UUID{Bytes: id, Valid: true},
		IsActive: pgtype.Bool{Bool: req.IsActive, Valid: true},
	}
	v, err := h.service.UpdateVehicleStatus(r.Context(), arg)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusOK, v, "vehicle status updated")
}

// DeleteVehicleHTTP deletes a vehicle.
// @Summary Delete vehicle
// @Tags vehicles
// @Produce json
// @Security BearerAuth
// @Param id query string true "Vehicle ID"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/vehicles [delete]
func (h *VehicleHandler) DeleteVehicleHTTP(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		utils.RespondError(w, http.StatusBadRequest, "id is required")
		return
	}
	id, err := uuid.Parse(idStr)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.service.DeleteVehicle(r.Context(), pgtype.UUID{Bytes: id, Valid: true}); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusOK, nil, "vehicle deleted")
}
