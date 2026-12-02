package main

import (
	"math"
	"testing"
	"time"

	"navapi/sfa/api"
)

func TestCalculateMeridienneFindsTransitAndEqualAltitudePassages(t *testing.T) {
	utc := time.Date(2026, time.December, 2, 0, 0, 0, 0, time.UTC)
	req := meridienneRequest{
		Lat: 48, Lon: -4, Course: 90, Speed: 5,
		EyeHeight: 2, Temperature: 10, Pressure: 1010, Precision: 1,
		Limb: string(api.LimbeInferieur),
	}

	got, err := calculateMeridienne(req, utc)
	if err != nil {
		t.Fatal(err)
	}
	transit, err := time.Parse(time.RFC3339, got.TransitUTC)
	if err != nil {
		t.Fatal(err)
	}
	pos := meridiennePositionAt(req, utc, transit)
	sun, ok := api.CorpsParID("soleil")
	if !ok {
		t.Fatal("Soleil absent du catalogue")
	}
	eph, err := api.Ephemerides(sun, transit)
	if err != nil {
		t.Fatal(err)
	}
	if lha := signedLHA(eph, pos.lon); math.Abs(lha) > 1e-6 {
		t.Fatalf("transit local hors méridien : LHA %.8f°", lha)
	}
	if got.Hs == nil || len(got.Samples) != 73 {
		t.Fatalf("prévision incomplète : Hs=%v, échantillons=%d", got.Hs, len(got.Samples))
	}
	reduced, err := api.ReductionVisee(api.Visee{
		Corps: sun, UTC: transit, Hs: *got.Hs,
		HauteurOeil: req.EyeHeight, ErreurIndex: req.IndexError, Collimation: req.Collimation,
		CorrectionDiverse: req.Extra, Temperature: req.Temperature, Pression: req.Pressure,
		Limbe: api.Limbe(req.Limb), AvecPosition: true, Lat: pos.lat, Lon: pos.lon,
	})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(reduced.Ho-got.Hc) > 1e-5 {
		t.Fatalf("Hs prévue ne redonne pas Hc après réduction : Ho=%.6f° Hc=%.6f°", reduced.Ho, got.Hc)
	}
	if len(got.Passages) == 0 {
		t.Fatal("aucun couple de passages à hauteur égale calculé")
	}
	for _, passage := range got.Passages {
		before, err := time.Parse(time.RFC3339, passage.BeforeUTC)
		if err != nil {
			t.Fatal(err)
		}
		after, err := time.Parse(time.RFC3339, passage.AfterUTC)
		if err != nil {
			t.Fatal(err)
		}
		mean, err := time.Parse(time.RFC3339, passage.MeanUTC)
		if err != nil {
			t.Fatal(err)
		}
		if !before.Before(transit) || !after.After(transit) || math.Abs(mean.Sub(transit).Seconds()) > 1800 {
			t.Fatalf("passage égal incohérent : avant=%s transit=%s après=%s moyenne=%s",
				before, transit, after, mean)
		}
	}

	observedReq := req
	observedReq.HsObserved = got.Hs
	observed, err := calculateMeridienne(observedReq, utc)
	if err != nil {
		t.Fatal(err)
	}
	if observed.ObservedHo == nil || math.Abs(*observed.ObservedHo-got.Hc) > 1e-5 {
		t.Fatalf("Hs observée mal réduite : Ho=%v, Hc=%.6f°", observed.ObservedHo, got.Hc)
	}
	if observed.ObservedLat == nil || math.Abs(*observed.ObservedLat-req.Lat) > 0.05 {
		t.Fatalf("latitude vraie non retrouvée par la méridienne : latitude=%v, attendue %.3f°", observed.ObservedLat, req.Lat)
	}
}

func TestCalculateMeridienneForPolaris(t *testing.T) {
	utc := time.Date(2026, time.December, 2, 0, 0, 0, 0, time.UTC)
	req := meridienneRequest{
		Body: "polaris", Lat: 48, Lon: -4, Course: 0, Speed: 0,
		EyeHeight: 2, Temperature: 10, Pressure: 1010, Precision: 1,
		Limb: string(api.LimbeCentre),
	}
	got, err := calculateMeridienne(req, utc)
	if err != nil {
		t.Fatal(err)
	}
	transit, err := time.Parse(time.RFC3339Nano, got.TransitUTC)
	if err != nil {
		t.Fatal(err)
	}
	polaris, ok := api.CorpsParID("polaris")
	if !ok {
		t.Fatal("Polaris absente du catalogue")
	}
	eph, err := api.Ephemerides(polaris, transit)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(signedLHA(eph, req.Lon)) > 1e-6 {
		t.Fatalf("passage de Polaris hors méridien : LHA %.8f°", signedLHA(eph, req.Lon))
	}
	if got.Body != "polaris" || got.WindowMins != 360 || got.Hs == nil || len(got.Samples) != 145 || len(got.Passages) == 0 {
		t.Fatalf("prévision de Polaris incomplète : %+v, échantillons=%d passages=%d", got, len(got.Samples), len(got.Passages))
	}
}

func TestMeridiennePositionAtAdvancesAlongCourse(t *testing.T) {
	start := time.Date(2026, time.December, 2, 0, 0, 0, 0, time.UTC)
	req := meridienneRequest{Lat: 0, Lon: 0, Course: 90, Speed: 10}
	got := meridiennePositionAt(req, start, start.Add(6*time.Hour))
	if got.lat < -1e-8 || got.lat > 1e-8 || got.lon < 0.9 || got.lon > 1.1 {
		t.Fatalf("position estimée après 60 Mn vers l'est incorrecte : %+v", got)
	}

	req.Lat = 60
	got = meridiennePositionAt(req, start, start.Add(6*time.Hour))
	if math.Abs(got.lat-60) > 1e-8 || math.Abs(got.lon-2) > 0.02 {
		t.Fatalf("cap constant vers l'est à 60°N incorrect : %+v", got)
	}
}
