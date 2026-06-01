package driver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/sudankdk/rider/shared/utils"
)

type DriverHandler struct {
	service *DriverService
}

func NewDriverHandler(service *DriverService) *DriverHandler {
	return &DriverHandler{service: service}
}

// CreateProfileHTTP creates a driver profile.
// @Summary Create driver profile
// @Tags drivers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body DriverProfileDTO true "Driver profile payload"
// @Success 201 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/drivers/profile [post]
func (h *DriverHandler) CreateProfileHTTP(w http.ResponseWriter, r *http.Request) {
	var dto DriverProfileDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid request payload: "+err.Error())
		return
	}

	profile, err := h.service.CreateDriverProfile(r.Context(), dto)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondSuccess(w, http.StatusCreated, profile, "driver profile created successfully")
}

// UpdateLocationHTTP updates a driver's live location.
// @Summary Update driver location
// @Tags drivers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body object{lat=number,lng=number} true "Location payload"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/drivers/location [post]
func (h *DriverHandler) UpdateLocationHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Latitude  float64 `json:"lat"`
		Longitude float64 `json:"lng"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid request payload: "+err.Error())
		return
	}

	if req.Latitude < -90 || req.Latitude > 90 {
		utils.RespondError(w, http.StatusBadRequest, "latitude must be between -90 and 90")
		return
	}

	if req.Longitude < -180 || req.Longitude > 180 {
		utils.RespondError(w, http.StatusBadRequest, "longitude must be between -180 and 180")
		return
	}

	err := h.service.UpdateDriverLocation(r.Context(), req.Latitude, req.Longitude)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondSuccess(w, http.StatusOK, nil, "driver location updated successfully")
}

// GetNearbyDriversHTTP returns nearby drivers for a coordinate.
// @Summary Get nearby drivers
// @Tags drivers
// @Produce json
// @Param lat query number true "Latitude"
// @Param lng query number true "Longitude"
// @Param radius query number false "Radius in km"
// @Success 200 {array} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/drivers/nearby [get]
func (h *DriverHandler) GetNearbyDriversHTTP(w http.ResponseWriter, r *http.Request) {
	latStr := r.URL.Query().Get("lat")
	lngStr := r.URL.Query().Get("lng")
	radiusStr := r.URL.Query().Get("radius")

	if latStr == "" || lngStr == "" {
		utils.RespondError(w, http.StatusBadRequest, "latitude and longitude are required")
		return
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid latitude")
		return
	}

	lng, err := strconv.ParseFloat(lngStr, 64)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid longitude")
		return
	}

	if lat < -90 || lat > 90 {
		utils.RespondError(w, http.StatusBadRequest, "latitude out of range")
		return
	}

	if lng < -180 || lng > 180 {
		utils.RespondError(w, http.StatusBadRequest, "longitude out of range")
		return
	}

	radius := 5.0 // default radius in km
	if radiusStr != "" {
		radius, err = strconv.ParseFloat(radiusStr, 64)

		if radius <= 0 || radius > 50 {
			utils.RespondError(w, http.StatusBadRequest, "radius must be between 1 and 50 km")
			return
		}
		if err != nil {
			utils.RespondError(w, http.StatusBadRequest, "invalid radius")
			return
		}
	}

	drivers, err := h.service.GetNearbyDrivers(r.Context(), lng, lat, radius)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondSuccess(w, http.StatusOK, drivers, "nearby drivers retrieved successfully")
}

// AcceptRideHTTP accepts a ride for the authenticated driver.
// @Summary Accept ride
// @Tags drivers
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body object{ride_id=string} true "Ride acceptance payload"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/drivers/accept-ride [post]
func (h *DriverHandler) AcceptRideHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RideID string `json:"ride_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid request payload: "+err.Error())
		return
	}

	err := h.service.AcceptRide(r.Context(), req.RideID)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}

	utils.RespondSuccess(w, http.StatusOK, nil, "ride accepted successfully")
}
