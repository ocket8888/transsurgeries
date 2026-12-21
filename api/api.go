/*
 * Copyright (C) 2026 ocket8888
 *
 * This program is free software: you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation, either version 3 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * You should have received a copy of the GNU General Public License
 * along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */
package api

import (
	"github.com/go-chi/chi/v5"
	"github.com/ocket8888/transsurgeries/api/surgeons"
)

// AddRoutes adds all API route handlers to the given router.
func AddRoutes(r *chi.Mux) {
	r.Get("/api/surgeons", surgeons.GetSurgeons)
	r.Post("/api/surgeons", surgeons.CreateSurgeon)
	r.Put("/api/surgeons/{{ID}}", surgeons.UpdateSurgeon)
	r.Post("/api/surgeons/{ID}/photo", surgeons.ModifySurgeonPhoto)
}
