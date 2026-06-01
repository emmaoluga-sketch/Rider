package ride

import (
	"github.com/go-chi/chi/v5"
	_ "github.com/sudankdk/rider/cmd/docs"
)

func RegisterRideRoutes(r chi.Router, h *RideHandler) {
	r.Route("/api/v1/rides", func(r chi.Router) {
		// Public routes
		r.Get("/active", h.ListActiveRidesHTTP)
	})
}
