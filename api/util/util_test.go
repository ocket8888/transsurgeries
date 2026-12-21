package util

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func ExampleGetRouteParameterInt() {
	r := httptest.NewRequest(http.MethodGet, "/thingy/2", nil)
	router := chi.NewRouter()
	router.Get("/thingy/{ID}", http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		id, err := GetRouteParameterInt(r, "ID")
		if err != nil {
			fmt.Println(err.Error())
		} else {
			fmt.Println(id)
		}
	}))
	router.ServeHTTP(nil, r)

	// Output: 2
}

func ExampleGetRouteParameterUint() {
	r := httptest.NewRequest(http.MethodGet, "/thingy/2", nil)
	router := chi.NewRouter()
	router.Get("/thingy/{ID}", http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		id, err := GetRouteParameterUint(r, "ID")
		if err != nil {
			fmt.Println(err.Error())
		} else {
			fmt.Println(id)
		}
	}))
	router.ServeHTTP(nil, r)

	// Output: 2
}

func TestGetRouteParameterInt(t *testing.T) {
	router := chi.NewRouter()
	var err error
	router.Get("/thingy/{ID}/foo", http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, err = GetRouteParameterInt(r, "ID")
	}))

	router.ServeHTTP(nil, httptest.NewRequest(http.MethodGet, "/thingy//foo", nil))
	if err == nil {
		t.Error("didn't receive expected error with missing route parameter")
	} else {
		t.Logf("received expected error with missing route parameter: %v", err)
	}
	err = nil

	router.ServeHTTP(nil, httptest.NewRequest(http.MethodGet, "/thingy/not.an.integer/foo", nil))
	if err == nil {
		t.Error("didn't receive expected error with non-numeric route parameter")
	} else {
		t.Logf("received expected error with non-numeric route parameter: %v", err)
	}
}

func TestGetRouteParameterUint(t *testing.T) {
	router := chi.NewRouter()
	var err error
	router.Get("/thingy/{ID}/foo", http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		_, err = GetRouteParameterUint(r, "ID")
	}))

	router.ServeHTTP(nil, httptest.NewRequest(http.MethodGet, "/thingy//foo", nil))
	if err == nil {
		t.Error("didn't receive expected error with missing route parameter")
	} else {
		t.Logf("received expected error with missing route parameter: %v", err)
	}
	err = nil

	router.ServeHTTP(nil, httptest.NewRequest(http.MethodGet, "/thingy/-2/foo", nil))
	if err == nil {
		t.Error("didn't receive expected error with negative route parameter")
	} else {
		t.Logf("received expected error with negative route parameter: %v", err)
	}
}

func Test_extName(t *testing.T) {
	for _, mType := range [][2]string{
		[2]string{"image/png", ".png"},
		// [2]string{"image/jpg", ".jpg"}, not supported
		[2]string{"image/jpeg", ".jpeg"},
		[2]string{"image/webp", ".webp"},
		[2]string{"image/svg+xml", ".svg"},
	} {
		ext, err := extName(mType[0])
		if err != nil {
			t.Errorf("failed to determine mime type: %v", err)
		}
		if ext != mType[1] {
			t.Errorf("extension incorrectly determined for MIME type '%s'; want: '%s', got: '%s'", mType[0], mType[1], ext)
		}
	}

	if _, err := extName("flibbertygibbit/"); err == nil {
		t.Error("didn't get expected error from a nonsense MIME type")
	} else {
		t.Logf("received expected error from a nonsense MIME type: %v", err)
	}

	if _, err := extName("text/html"); err == nil {
		t.Error("didn't get expected error from an unsupported MIME type")
	} else {
		t.Logf("received expected error from an unsupported MIME type: %v", err)
	}
}
