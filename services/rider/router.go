package rider

import (
	"github.com/go-chi/chi/v5"
	_ "github.com/sudankdk/rider/cmd/docs"
)

func RegisterRiderRoutes(r chi.Router, h *RiderHandler) {
	r.Route("/api/v1/riders", func(r chi.Router) {
		r.Post("/profile", h.CreateProfileHTTP)
		r.Put("/profile", h.UpdateProfileHTTP)
		r.Post("/request", h.RequestRideHTTP)
		r.Post("/rating", h.UpdateRatingHTTP)
	})
}
