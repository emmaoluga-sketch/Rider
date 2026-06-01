package auth

import (
	"github.com/go-chi/chi/v5"
	_ "github.com/sudankdk/rider/cmd/docs"
)

func RegisterAuthRoutes(r chi.Router, h *AuthHandler) {
	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Post("/register", h.RegisterHTTP)
		r.Post("/login", h.LoginHTTP)
	})
}
