// Package middlewares defines middleware for use with the transsurgeries API.
package middlewares

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"time"
)

// AddTimeout returns a middleware that adds the given timeout to the request
// context.
func AddTimeout(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx, cancelFunc := context.WithTimeout(r.Context(), time.Minute)
			defer cancelFunc()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AddTransaction returns a middleware that adds transactions from the given
// database to the request's context. It is added under the "tx" value key.
func AddTransaction(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tx, err := db.BeginTx(r.Context(), nil)
			if err != nil {
				fmt.Fprintf(os.Stderr, "failed to create transaction: %v\n", err)
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}
			defer tx.Commit()

			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), "tx", tx)))
		})
	}
}
