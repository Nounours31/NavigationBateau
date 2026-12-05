package main

import (
	"encoding/json"
	"os"
	"testing"

	"navapi/sfa/api"
)

// TestDumpTideFixtures écrit des réponses réelles de computeTide dans le fichier
// indiqué par TIDE_FIXTURES (ignoré sinon). Utilisé par .agent-scripts/smoke_maree.mjs
// pour tester le rendu de l'onglet Marée sans navigateur.
func TestDumpTideFixtures(t *testing.T) {
	path := os.Getenv("TIDE_FIXTURES")
	if path == "" {
		t.Skip("TIDE_FIXTURES non défini")
	}
	p1003, p1030 := 1003.0, 1030.0
	h3 := 3.0
	base := func() api.TideRequest {
		return api.TideRequest{
			First:  api.TideExtreme{Time: "06:30", Height: 5.2, Kind: "high"},
			Second: api.TideExtreme{Time: "12:45", Height: 1.4, Kind: "low"},
		}
	}
	scenarios := map[string]api.TideRequest{}
	r := base()
	r.Query = api.TideQuery{Mode: "time", Time: "09:00"}
	scenarios["time_nopressure"] = r
	r = base()
	r.Query = api.TideQuery{Mode: "time", Time: "09:00"}
	r.Pressure = &p1003
	scenarios["time_p1003"] = r
	r = base()
	r.Query = api.TideQuery{Mode: "height", Height: &h3}
	r.Pressure = &p1003
	scenarios["height_p1003"] = r
	r = base()
	r.Query = api.TideQuery{Mode: "height", Height: &h3}
	r.Pressure = &p1030
	scenarios["height_p1030"] = r

	out := map[string]any{}
	for name, req := range scenarios {
		resp, err := api.ComputeTide(req)
		if err != nil {
			t.Fatalf("%s : %v", name, err)
		}
		out[name] = resp
	}
	data, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
