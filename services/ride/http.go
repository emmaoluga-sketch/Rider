package ride

import (
	"net/http"

	"github.com/sudankdk/rider/shared/utils"
)

type RideHandler struct {
	service *RideService
}

func NewRideHandler(service *RideService) *RideHandler {
	return &RideHandler{service: service}
}

// ListActiveRidesHTTP lists rides currently active in the system.
// @Summary List active rides
// @Tags rides
// @Produce json
// @Success 200 {array} object
// @Failure 500 {object} object
// @Router /api/v1/rides/active [get]
func (h *RideHandler) ListActiveRidesHTTP(w http.ResponseWriter, r *http.Request) {
	rides, err := h.service.GetActiveRideList(r.Context())
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, err.Error())
		return
	}
	utils.RespondSuccess(w, http.StatusOK, rides, "active rides retrieved successfully")
}
