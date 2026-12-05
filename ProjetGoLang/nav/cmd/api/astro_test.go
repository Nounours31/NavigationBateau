package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHandleAstroEtoilesHO249(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/astro/etoiles-ho249",
		strings.NewReader(`{"lat":0,"lon":0,"utc":"2025-03-20T00:00:00Z"}`))
	response := httptest.NewRecorder()

	handleAstroEtoilesHO249(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("statut %d, réponse : %s", response.Code, response.Body)
	}
	body := response.Body.Bytes()
	var result astroEtoilesHO249Response
	if err := json.Unmarshal(body, &result); err != nil {
		t.Fatal(err)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		t.Fatal(err)
	}
	if _, hasUTCStars := fields["etoiles"]; hasUTCStars {
		t.Error("la réponse ne doit plus contenir d’étoiles à l’UTC de référence")
	}
	if result.UTC != "2025-03-20T00:00:00Z" || result.Lat != 0 || result.Lon != 0 {
		t.Errorf("position/instant inattendu : %+v", result)
	}
	if result.Crepuscules.Matin == nil || result.Crepuscules.Soir == nil {
		t.Fatalf("les suggestions des deux crépuscules sont attendues : %+v", result.Crepuscules)
	}
	for _, moment := range []*astroEtoileHO249CrepusculeDTO{result.Crepuscules.Matin, result.Crepuscules.Soir} {
		if len(moment.Etoiles) > 5 {
			t.Errorf("%d étoiles proposées au crépuscule, maximum attendu : 5", len(moment.Etoiles))
		}
		if _, err := time.Parse(time.RFC3339Nano, moment.UTC); err != nil {
			t.Errorf("heure de crépuscule UTC invalide %q : %v", moment.UTC, err)
		}
		for _, etoile := range moment.Etoiles {
			if etoile.Corps.Type != "etoile" || etoile.Corps.Numero < 1 || etoile.Corps.Numero > 57 {
				t.Errorf("corps non sélectionné : %+v", etoile.Corps)
			}
			if etoile.Hc < 15 || etoile.Hc > 65 {
				t.Errorf("Hc hors de la plage de sélection au crépuscule : %.3f", etoile.Hc)
			}
		}
	}
}

func TestHandleAstroEtoilesHO249RequiertPositionEtUTC(t *testing.T) {
	for _, body := range []string{
		`{"lat":0,"lon":0}`,
		`{"utc":"2025-03-20T00:00:00Z","lat":0}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/api/astro/etoiles-ho249", strings.NewReader(body))
		response := httptest.NewRecorder()

		handleAstroEtoilesHO249(response, request)

		if response.Code != http.StatusUnprocessableEntity {
			t.Errorf("corps %s : statut %d, attendu %d", body, response.Code, http.StatusUnprocessableEntity)
		}
	}
}
