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

// Package surgeons contains API logic relating to Surgeons.
package surgeons

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type Surgeon struct {
	ID       uint64  `json:"id"`
	Name     string  `json:"name"`
	Location *string `json:"location"`
	Phone    *string `json:"phone"`
	Email    *string `json:"email"`
}

func GetSurgeons(w http.ResponseWriter, r *http.Request) {
	tx := r.Context().Value("tx").(*sql.Tx)

	rows, err := tx.Query("SELECT name, location, phone, email, id FROM surgeon")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to query surgeons: %v\n", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := rows.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "surgeon rows error: %v\n", err)
		}
		if err := rows.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "failed to close surgeon rows: %v\n", err)
		}
	}()

	surgeons := []Surgeon{}
	for rows.Next() {
		var surgeon Surgeon
		if err := rows.Scan(&surgeon.Name, &surgeon.Location, &surgeon.Phone, &surgeon.Email, &surgeon.ID); err != nil {
			fmt.Fprintf(os.Stderr, "failed to scan surgeon details: %v\n", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		surgeons = append(surgeons, surgeon)
	}

	bts, err := json.Marshal(surgeons)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to encode surgeons as JSON: %v\n", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Write(bts)
	w.Write([]byte{'\n'})
}
