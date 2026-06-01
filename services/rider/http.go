package rider

import (
	"encoding/json"
	"net/http"

	"github.com/sudankdk/rider/shared/utils"
)

type RiderHandler struct {
	service *RiderService
}

func NewRiderHandler(s *RiderService) *RiderHandler {
	return &RiderHandler{service: s}
}

// CreateProfileHTTP creates a rider profile.
// @Summary Create rider profile
// @Tags riders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body RiderProfileDTO true "Rider profile payload"
// @Success 201 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/riders/profile [post]
func (h *RiderHandler) CreateProfileHTTP(w http.ResponseWriter, r *http.Request) {
	var dto RiderProfileDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid payload: "+err.Error())
		return
	}
	profile, err := h.service.CreateRiderProfile(r.Context(), dto)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusCreated, profile, "rider profile created")
}

// RequestRideHTTP creates a ride request for the authenticated rider.
// @Summary Request ride
// @Tags riders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body RideRequestDTO true "Ride request payload"
// @Success 202 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/riders/request [post]
func (h *RiderHandler) RequestRideHTTP(w http.ResponseWriter, r *http.Request) {
	var dto RideRequestDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid payload: "+err.Error())
		return
	}
	if err := h.service.RequestRide(r.Context(), dto); err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusAccepted, nil, "ride requested")
}

// UpdateProfileHTTP updates a rider profile.
// @Summary Update rider profile
// @Tags riders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body RiderProfileDTO true "Rider profile payload"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/riders/profile [put]
func (h *RiderHandler) UpdateProfileHTTP(w http.ResponseWriter, r *http.Request) {
	var dto RiderProfileDTO
	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid payload: "+err.Error())
		return
	}
	profile, err := h.service.UpdateRiderProfile(r.Context(), dto)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusOK, profile, "profile updated")
}

// UpdateRatingHTTP updates a rider rating.
// @Summary Update rider rating
// @Tags riders
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param body body object{rating=number} true "Rating payload"
// @Success 200 {object} object
// @Failure 400 {object} object
// @Failure 500 {object} object
// @Router /api/v1/riders/rating [post]
func (h *RiderHandler) UpdateRatingHTTP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Rating float64 `json:"rating"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "invalid payload: "+err.Error())
		return
	}
	profile, err := h.service.UpdateRiderRating(r.Context(), req.Rating)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusOK, profile, "rating updated")
}
