package main

import (
	"net/http"

	"navapi/sfa/api"
)

func handleMeridienne(w http.ResponseWriter, r *http.Request) {
	var req api.MeridienneRequest
	if !decodeBody(w, r, &req) {
		return
	}
	utc, err := parseAstroTime(req.UTC)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !finite(req.Lat, req.Lon, req.Course, req.Speed, req.EyeHeight, req.IndexError,
		req.Collimation, req.Extra, req.Temperature, req.Pressure, req.Precision) {
		writeError(w, http.StatusBadRequest, "valeurs non numériques")
		return
	}
	out, err := api.CalculateMeridienne(req, utc)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, out)
}
