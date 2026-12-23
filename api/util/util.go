package util

import (
	"errors"
	"fmt"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

var allowedTypes []string = []string{
	".png",
	".jpg",
	".jpeg",
	".webp",
	".svg",
}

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

func extName(mimeType string) (string, error) {
	exts, err := mime.ExtensionsByType(mimeType)
	if err != nil {
		return "", fmt.Errorf("failed to determine data type: %w", err)
	}

	var ext string
	found := false
	for _, ext = range exts {
		ext = strings.ToLower(ext)
		for _, allowed := range allowedTypes {
			if ext == allowed {
				found = true
				break
			}
		}
		if found {
			break
		}
	}

	if !found {
		err = fmt.Errorf("no allowable file extension found for MIME type '%s'", mimeType)
	}

	return ext, err
}

func WriteImage(dest string, data []byte, mimeType string) error {
	ext, err := extName(mimeType)
	if err != nil {
		return err
	}
	fmt.Println(dest + ext)
	return os.WriteFile(dest+ext, data, 0660)
}
