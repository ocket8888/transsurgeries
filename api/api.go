// Package api handles all logic for the transsurgeries back-end API.
package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/ocket8888/transsurgeries/api/surgeons"
)

// AddRoutes adds all API route handlers to the given router.
func AddRoutes(r *chi.Mux) {
	r.Get("/surgeons", surgeons.GetSurgeons)
}
