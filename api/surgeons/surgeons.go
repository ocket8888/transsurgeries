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
 * MERCHANTABILITY or FITNESS FOR a PARTICULAR PURPOSE.  See the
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
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/ocket8888/transsurgeries/api/config"
	"github.com/ocket8888/transsurgeries/api/util"
)

type Surgeon struct {
	ID       uint64  `json:"id"`
	Name     string  `json:"name"`
	Location *string `json:"location"`
	Phone    *string `json:"phone"`
	Email    *string `json:"email"`
	Photo    *string `json:"photo"`
}

func (s *Surgeon) Sanitize() {
	s.Name = strings.TrimSpace(s.Name)
	if s.Email != nil {
		*s.Email = strings.TrimSpace(*s.Email)
		if (*s.Email) == "" {
			s.Email = nil
		}
	}
	if s.Location != nil {
		*s.Location = strings.TrimSpace(*s.Location)
		if (*s.Location) == "" {
			s.Location = nil
		}
	}
	if s.Phone != nil {
		*s.Phone = strings.TrimSpace(*s.Phone)
		if (*s.Phone) == "" {
			s.Phone = nil
		}
	}
}

func GetSurgeons(w http.ResponseWriter, r *http.Request) {
	tx, ok := r.Context().Value("tx").(*sql.Tx)
	if !ok {
		fmt.Fprintln(os.Stderr, "corrupt or missing database transaction")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	rows, err := tx.Query("SELECT name, location, phone, email, id, photo FROM surgeon")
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
		if err := rows.Scan(&surgeon.Name, &surgeon.Location, &surgeon.Phone, &surgeon.Email, &surgeon.ID, &surgeon.Photo); err != nil {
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

// ModifySurgeonPhoto processes a request to change or set the photo associated
// with a particular surgeon.
func ModifySurgeonPhoto(w http.ResponseWriter, r *http.Request) {
	tx, ok := r.Context().Value("tx").(*sql.Tx)
	if !ok {
		fmt.Fprintln(os.Stderr, "corrupt or missing database transaction")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	cfg, ok := r.Context().Value("cfg").(*config.Config)
	if !ok {
		fmt.Fprintln(os.Stderr, "corrupt or missing server configuration")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	surgeonID, err := util.GetRouteParameterUint(r, "ID")
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(err.Error()))
		w.Write([]byte{'\n'})
		return
	}

	var exists bool
	err = tx.QueryRowContext(r.Context(), "SELECT EXISTS(SELECT * FROM surgeon WHERE id = $1)", surgeonID).Scan(&exists)
	if !exists || errors.Is(err, sql.ErrNoRows) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprintf(w, "no such surgeon: #%d\n", surgeonID)
		return
	}
	if err != nil {
		panic(fmt.Errorf("failed to query for surgeon: %w", err))
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		panic(fmt.Errorf("failed to read request body: %w", err))
	}

	mime := r.Header.Get("Content-Type")
	if mime == "" {
		w.WriteHeader(http.StatusUnsupportedMediaType)
		w.Write([]byte("no/unsupported Content-Type provided\n"))
	}

	photoPath := cfg.SurgeonDir(surgeonID) + string(os.PathSeparator) + "photo"
	err = util.WriteImage(photoPath, body, mime)
	if err != nil {
		panic(fmt.Errorf("failed to write surgeon photo file: %w", err))
	}

	if _, err = tx.Exec("UPDATE surgeon SET photo = $1 WHERE id = $2", photoPath, surgeonID); err != nil {
		tx.Rollback()
		panic(fmt.Errorf("failed to update surgeon record to reflect photo location"))
	}

	w.WriteHeader(http.StatusOK)
}

func CreateSurgeon(w http.ResponseWriter, r *http.Request) {
	tx, ok := r.Context().Value("tx").(*sql.Tx)
	if !ok {
		fmt.Fprintln(os.Stderr, "corrupt or missing database transaction")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	cfg, ok := r.Context().Value("cfg").(*config.Config)
	if !ok {
		fmt.Fprintln(os.Stderr, "corrupt or missing server configuration")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var surgeon Surgeon
	err := json.NewDecoder(r.Body).Decode(&surgeon)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	surgeon.Sanitize()
	if surgeon.Name == "" {
		http.Error(w, "name may not be empty", http.StatusBadRequest)
		return
	}

	row := tx.QueryRowContext(r.Context(), `INSERT INTO surgeon("name", phone, email, "location") VALUES ($1, $2, $3, $4) RETURNING id`, surgeon.Name, surgeon.Phone, surgeon.Email, surgeon.Location)
	if err = row.Err(); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		fmt.Fprintf(os.Stderr, "failed to insert surgeon: %v\n", err)
		tx.Rollback()
		return
	}

	if err = row.Scan(&surgeon.ID); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		fmt.Fprintf(os.Stderr, "failed to scan surgeon ID after insertion: %v\n", err)
		tx.Rollback()
		return
	}

	if err = os.Mkdir(cfg.SurgeonDir(surgeon.ID), 0660); err != nil {
		tx.Rollback()
		panic(fmt.Errorf("failed to create surgeon directory: %w", err))
	}

	w.Header().Set("Location", "/surgeons/"+strconv.FormatUint(surgeon.ID, 10))
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(surgeon)
	if err != nil {
		// cant return an error response at this point, so we dont roll back the transaction
		fmt.Fprintf(os.Stderr, "failed to re-encode surgeon after insertion: %v\n", err)
		return
	}
	w.Write([]byte{'\n'})
}

func UpdateSurgeon(w http.ResponseWriter, r *http.Request) {
	tx, ok := r.Context().Value("tx").(*sql.Tx)
	if !ok {
		fmt.Fprintln(os.Stderr, "corrupt or missing database transaction")
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var surgeon Surgeon
	err := json.NewDecoder(r.Body).Decode(&surgeon)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	surgeon.Sanitize()
	if surgeon.Name == "" {
		http.Error(w, "name may not be empty", http.StatusBadRequest)
		return
	}

	row := tx.QueryRow(`UPDATE surgeon SET name = $1, phone = $2, email = $3, location = $4, photo = $5 WHERE id = $6`, surgeon.Name, surgeon.Phone, surgeon.Email, surgeon.Location, surgeon.Photo, surgeon.ID)
	if err = row.Err(); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		fmt.Fprintf(os.Stderr, "failed to update surgeon: %v\n", err)
		tx.Rollback()
		return
	}

	if err = json.NewEncoder(w).Encode(surgeon); err != nil {
		fmt.Fprintf(os.Stderr, "failed to re-encode surgeon after update: %v\n", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		tx.Rollback()
		return
	}

	w.Write([]byte{'\n'})
}
