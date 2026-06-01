package vehicle

import (
	"github.com/go-chi/chi/v5"
	_ "github.com/sudankdk/rider/cmd/docs"
)

func RegisterVehicleRoutes(r chi.Router, h *VehicleHandler) {
	r.Route("/api/v1/vehicles", func(r chi.Router) {
		r.Post("/", h.CreateVehicleHTTP)
		r.Get("/", h.GetVehicleByIDHTTP)
		r.Get("/by-driver", h.GetVehiclesByDriverHTTP)
		r.Put("/", h.UpdateVehicleHTTP)
		r.Patch("/status", h.UpdateVehicleStatusHTTP)
		r.Delete("/", h.DeleteVehicleHTTP)
	})
}
