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
