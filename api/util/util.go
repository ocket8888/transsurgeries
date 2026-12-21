package util

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// GetRouteParameterInt gets a parameter from the request path by the given key
// (name) and parses it as a 64-bit integer.
func GetRouteParameterInt(r *http.Request, key string) (int64, error) {
	val := strings.TrimSpace(chi.URLParam(r, key))
	if val == "" {
		return 0, errors.New("missing value")
	}
	ret, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		err = fmt.Errorf("invalid integer '%s': %w", val, err)
	}
	return ret, err
}

// GetRouteParameterUint gets a parameter from the request path by the given key
// (name) and parses it as a 64-bit, unsigned integer.
func GetRouteParameterUint(r *http.Request, key string) (uint64, error) {
	val := strings.TrimSpace(chi.URLParam(r, key))
	if val == "" {
		return 0, errors.New("missing value")
	}
	ret, err := strconv.ParseUint(val, 10, 64)
	if err != nil {
		err = fmt.Errorf("invalid unsigned integer '%s': %w", val, err)
	}
	return ret, err
}
