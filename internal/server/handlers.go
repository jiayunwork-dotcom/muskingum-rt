package server

import (
	"net/http"

	"muskingum-rt/internal/routing"
)

type coeffsRequest struct {
	K  float64 `json:"K"`
	X  float64 `json:"X"`
	Dt float64 `json:"dt"`
}

type routeRequest struct {
	K      float64   `json:"K"`
	X      float64   `json:"X"`
	Dt     float64   `json:"dt"`
	Inflow []float64 `json:"inflow"`
}

func coeffsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	var req coeffsRequest
	if !readJSON(w, r, &req) {
		return
	}
	coeffs, err := routing.ComputeCoeffs(req.K, req.X, req.Dt)
	if err != nil {
		writeValidationOutcome(w, err)
		return
	}
	writeJSON(w, http.StatusOK, coeffs)
}

func routeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		methodNotAllowed(w, "POST")
		return
	}
	var req routeRequest
	if !readJSON(w, r, &req) {
		return
	}
	result, err := routing.Route(req.K, req.X, req.Dt, req.Inflow)
	if err != nil {
		badRequest(w, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}

func versionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		methodNotAllowed(w, "GET")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"name":    "muskingum-rt",
		"version": "1.0.0",
	})
}
