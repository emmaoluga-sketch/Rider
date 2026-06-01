package driver

import (
	"github.com/go-chi/chi/v5"
	_ "github.com/sudankdk/rider/cmd/docs"
	"github.com/sudankdk/rider/shared/middleware"
)

func RegisterDriverRoutes(r chi.Router, h *DriverHandler) {
	r.Route("/api/v1/drivers", func(r chi.Router) {
		// Public routes
		r.Get("/nearby", h.GetNearbyDriversHTTP)

		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthMiddleware())
			r.Post("/profile", h.CreateProfileHTTP)
			r.Put("/location", h.UpdateLocationHTTP)
			r.Post("/accept", h.AcceptRideHTTP)
		})
	})
}
