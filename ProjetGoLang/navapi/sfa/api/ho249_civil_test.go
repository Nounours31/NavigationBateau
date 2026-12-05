package api

import (
	"math"
	"testing"
	"time"
)

func TestEtoilesHO249AuxCrepuscules(t *testing.T) {
	utc := time.Date(2026, time.December, 2, 12, 0, 0, 0, time.UTC)
	got, err := EtoilesHO249AuxCrepuscules(45, 5, utc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Matin == nil || got.Soir == nil {
		t.Fatalf("les deux crépuscules sont attendus : %+v", got)
	}
	if !got.Matin.UTC.Before(utc) || !got.Soir.UTC.After(utc) {
		t.Fatalf("crépuscules inattendus autour de l'instant de référence : matin=%s soir=%s",
			got.Matin.UTC, got.Soir.UTC)
	}

	sun, _ := CorpsParID("soleil")
	for _, crepuscule := range []*EtoileHO249Crepuscule{got.Matin, got.Soir} {
		eph, err := Ephemerides(sun, crepuscule.UTC)
		if err != nil {
			t.Fatal(err)
		}
		_, altitude, _ := HauteurAzimut(45, 5, eph)
		if math.Abs(altitude-civilTwilightAltitude) > 1e-5 {
			t.Errorf("altitude du Soleil au crépuscule : %.8f°, attendu %.1f°", altitude, civilTwilightAltitude)
		}
		for _, etoile := range crepuscule.Etoiles {
			if etoile.Corps.Numero < 1 || etoile.Corps.Numero > 57 {
				t.Errorf("étoile non sélectionnée : %+v", etoile.Corps)
			}
			if etoile.Hc < 15 || etoile.Hc > 65 {
				t.Errorf("Hc hors limites au crépuscule : %.4f°", etoile.Hc)
			}
		}
	}
}

func TestEtoilesHO249AuxCrepusculesSansPassage(t *testing.T) {
	utc := time.Date(2026, time.June, 21, 12, 0, 0, 0, time.UTC)
	got, err := EtoilesHO249AuxCrepuscules(90, 0, utc)
	if err != nil {
		t.Fatal(err)
	}
	if got.Matin != nil || got.Soir != nil {
		t.Fatalf("aucun crépuscule civil attendu au pôle Nord au solstice d'été : %+v", got)
	}
}
