package api

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func TestHauteurAzimutReference(t *testing.T) {
	// Capture d'écran : Soleil le 02/12/2026 à 07:25:22 UTC, longitude 5,02°E ; la capture
	// donne Hc 26,95° et Zn 114,53° pour une latitude d'environ 0,5°S.
	c, _ := CorpsParID("soleil")
	e, _ := Ephemerides(c, time.Date(2026, 12, 2, 7, 25, 22, 0, time.UTC))
	lha, hc, zn := HauteurAzimut(-0.5, 5.02, e)
	proche(t, "LHA", lha, 299.03, 0.02)
	proche(t, "Hc", hc, 26.95, 0.05)
	proche(t, "Zn", zn, 114.53, 0.1)
}

var casAzimutVBA = []struct {
	lat, dec, lha, hc, z, zn float64
}{
	{46.1, 23.1405, 327.1268, 54.9531, 119.6388333, 119.6388333},
	{40.0166, 23.1416, 334.5525, 62.6997, 120.5195, 120.5195},
	{39.85, 23.135, 4.7818, 72.8023, 164.973, 195.0268},
	{27.25, 23.12667, 328.935, 61.66167, 91.4, 91.4},
	{-0.5, 23.14167, 336.8067, 57.32667, 137.8696, 42.13041},
	{57.25, 23.13333, 351.525, 55.33167, 166.2, 166.2},
	{57.03667, 23.13, 13.66833, 54.6633, 157.93, 202.1},
	{-20.1667, 23.14833, 326.7683, 35.90333, 141.5297, 38.5},
	{-33.3333, 23.145, 323.8583, 23.85333, 143.6321, 36.4},
	{34.0333, 23.14333, 345.005, 72.94833, 125.8, 125.8},
	{33.86167, 23.14167, 6.21, 77.98167, 151.47, 208.5},
	{15.5, 23.12667, 351.4917, 78.93167, 45.1, 45.1},
	{15.5, 23.12333, 7.881667, 79.355, 43.0541, 316.9},
	{-10, -57.1083, 336.7, 39.56833, 16.2, 163.8},
	{-10, 9.986667, 35.72333, 49.22667, 118.3, 298.3},
	{-10, 15.07167, 321.385, 44.25667, 122.7, 57.3},
	{33.85, -26.4867, 38.79833, 19.32333, 143.53, 216.5},
	{52.0333, -16.745, 339.5117, 18.94833, 159.2, 159.2},
	{52.0333, 11.84833, 289.055, 21.005, 97.7, 97.7},
	{52.0333, -8.17, 3.015, 29.74167, 176.56, 183.4},
	{52.0333, 45.37167, 132.1533, 15.725, 32.75, 327.2},
	{52.0333, 23.58, 51.99833, 41.49167, 105.4, 254.6},
}

func TestHauteurAzimutCasVBA(t *testing.T) {
	for i, tt := range casAzimutVBA {
		t.Run(fmt.Sprintf("cas_%d", i+1), func(t *testing.T) {
			e := Ephemeride{Dec: tt.dec, GHA: tt.lha}
			lha, hc, _ := HauteurAzimut(tt.lat, 0, e)
			proche(t, "LHA", lha, tt.lha, 1e-9)
			// Les écarts Hc indiqués dans la feuille VBA vont jusqu'à 0,00375°.
			proche(t, "Hc", hc, tt.hc, 0.005)
		})
	}
}

func TestAzimutCasVBA(t *testing.T) {
	for i, tt := range casAzimutVBA {
		t.Run(fmt.Sprintf("cas_%d", i+1), func(t *testing.T) {
			e := Ephemeride{Dec: tt.dec, GHA: tt.lha}
			z, zn := Azimut(tt.lat, 0, e)
			// Les valeurs de la feuille VBA sont arrondies au dixième de degré au plus.
			proche(t, "Z", z, tt.z, 0.05)
			proche(t, "Zn", zn, tt.zn, 0.05)
		})
	}
}

func TestHauteurAzimutCasLimites(t *testing.T) {
	e := Ephemeride{Dec: 0, GHA: 0}
	// Corps au méridien supérieur, sur l'équateur : hauteur 90°.
	_, hc, _ := HauteurAzimut(0, 0, e)
	proche(t, "hauteur au zénith", hc, 90, 1e-9)
	// Corps à l'ouest (LHA = 90°) sur l'équateur : Zn = 270°.
	e.GHA = 90
	_, hc, zn := HauteurAzimut(0, 0, e)
	proche(t, "hauteur à l'horizon", hc, 0, 1e-9)
	proche(t, "azimut à l'ouest", zn, 270, 1e-9)
	// Étoile polaire théorique (Dec 89,9°) vue de 45°N avec LHA = 10° : la hauteur vaut
	// latitude + 0,1° × cos(LHA) = 45,0985° (et non 44,9° : l'attendu initial était faux),
	// et l'azimut est le Nord.
	e = Ephemeride{Dec: 89.9, GHA: 10}
	_, hc, zn = HauteurAzimut(45, 0, e)
	proche(t, "hauteur polaire", hc, 45+0.1*math.Cos(10*math.Pi/180), 0.001)
	proche(t, "azimut polaire", ephNorm180(zn), 0, 1)
}

func TestDepressionEtRefraction(t *testing.T) {
	proche(t, "dépression 2 m", Depression(2), 2.489, 0.001)
	proche(t, "dépression 0 m", Depression(0), 0, 0)
	// Almanach nautique : réfraction de 1,7' pour une hauteur apparente d'environ 30°.
	proche(t, "réfraction à 30°", Refraction(29.96, TemperatureStandard, PressionStandard), 1.7, 0.05)
	// Hauteur de 10° : environ 5,3'.
	proche(t, "réfraction à 10°", Refraction(10, TemperatureStandard, PressionStandard), 5.3, 0.1)
	// Pression plus forte et air plus froid : réfraction plus grande.
	if Refraction(10, -10, 1030) <= Refraction(10, 10, 1010) {
		t.Error("la réfraction doit augmenter avec la pression et diminuer avec la température")
	}
}

func visee(t *testing.T, mod func(*Visee)) ResultatVisee {
	t.Helper()
	c, _ := CorpsParID("soleil")
	v := Visee{
		Corps: c, UTC: time.Date(2026, 12, 2, 7, 25, 22, 0, time.UTC),
		Hs: 26.5, HauteurOeil: 2, Temperature: TemperatureStandard, Pression: PressionStandard,
		Limbe: LimbeInferieur, AvecPosition: true, Lat: -0.5, Lon: 5.02,
	}
	if mod != nil {
		mod(&v)
	}
	r, err := ReductionVisee(v)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestReductionViseeEtapes(t *testing.T) {
	r := visee(t, func(v *Visee) { v.ErreurIndex = 1.5; v.Collimation = 0.5; v.CorrectionDiverse = 0.2 })
	proche(t, "correction d'index", r.CorrIndex, -1.5, 1e-9)
	proche(t, "collimation", r.CorrCollimation, -0.5, 1e-9)
	proche(t, "dépression", r.Depression, 2.489, 0.001)
	wantHa := 26.5 + (-1.5-0.5+0.2-2.489)/60
	proche(t, "Ha", r.Ha, wantHa, 1e-6)
	if r.DemiDiametre < 15 || r.DemiDiametre > 17 {
		t.Errorf("demi-diamètre du Soleil attendu vers 16', obtenu %.2f", r.DemiDiametre)
	}
	if r.Parallaxe <= 0 || r.Parallaxe > 0.2 {
		t.Errorf("parallaxe du Soleil attendue vers 0,1', obtenue %.3f", r.Parallaxe)
	}
	proche(t, "Ho", r.Ho, r.Ha+(-r.Refraction+r.DemiDiametre+r.Parallaxe)/60, 1e-9)
}

func TestReductionViseeLimbe(t *testing.T) {
	inf := visee(t, nil)
	sup := visee(t, func(v *Visee) { v.Limbe = LimbeSuperieur })
	centre := visee(t, func(v *Visee) { v.Limbe = LimbeCentre })
	// La parallaxe dépend de la hauteur (donc du limbe) : l'écart n'est pas exactement 2·SD,
	// mais il reste à moins de 0,001' (la parallaxe du Soleil vaut 0,1').
	proche(t, "écart limbes", (inf.Ho-sup.Ho)*60, 2*inf.DemiDiametre, 1e-3)
	proche(t, "centre", (inf.Ho-centre.Ho)*60, inf.DemiDiametre, 1e-3)

	// Une étoile n'a pas de demi-diamètre, quel que soit le limbe saisi.
	etoile, _ := CorpsParID("sirius")
	r := visee(t, func(v *Visee) { v.Corps = etoile; v.Limbe = LimbeInferieur })
	if r.DemiDiametre != 0 || r.LimbeApplique != LimbeCentre {
		t.Errorf("une étoile ne doit pas recevoir de demi-diamètre : %+v", r.DemiDiametre)
	}
}

func TestReductionViseeIntercept(t *testing.T) {
	r := visee(t, nil)
	// On décale la hauteur lue de l'intercept obtenu : le nouvel intercept doit être nul.
	r2 := visee(t, func(v *Visee) { v.Hs -= r.Intercept / 60 })
	proche(t, "intercept après correction", r2.Intercept, 0, 0.05)
	// Une hauteur 5' plus forte donne un intercept supérieur de 5' (« vers »).
	r3 := visee(t, func(v *Visee) { v.Hs += 5.0 / 60 })
	proche(t, "variation de l'intercept", r3.Intercept-r.Intercept, 5, 0.05)
	if r3.Intercept > 0 && r3.InterceptTexte != "vers" {
		t.Errorf("intercept positif = vers, obtenu %q", r3.InterceptTexte)
	}
	if r3.Intercept < 0 && r3.InterceptTexte != "contre" {
		t.Errorf("intercept négatif = contre, obtenu %q", r3.InterceptTexte)
	}
}

func TestReductionViseeLune(t *testing.T) {
	lune, _ := CorpsParID("lune")
	r := visee(t, func(v *Visee) { v.Corps = lune; v.Hs = 40 })
	if r.Parallaxe < 30 || r.Parallaxe > 60 {
		t.Errorf("parallaxe en hauteur de la Lune attendue entre 30' et 60', obtenue %.2f'", r.Parallaxe)
	}
	if r.DemiDiametre < 14 || r.DemiDiametre > 17 {
		t.Errorf("demi-diamètre de la Lune attendu entre 14' et 17', obtenu %.2f'", r.DemiDiametre)
	}
}

func TestReductionViseeSansPosition(t *testing.T) {
	r := visee(t, func(v *Visee) { v.AvecPosition = false })
	if r.AvecPosition || r.Hc != 0 || r.Intercept != 0 {
		t.Error("sans position, ni Hc ni intercept ne doivent être calculés")
	}
}

func TestReductionViseeErreurs(t *testing.T) {
	c, _ := CorpsParID("soleil")
	base := Visee{Corps: c, UTC: time.Date(2026, 12, 2, 7, 25, 22, 0, time.UTC), Hs: 30, Limbe: LimbeInferieur}
	cas := map[string]func(*Visee){
		"hauteur négative":     func(v *Visee) { v.Hs = -1 },
		"hauteur > 90":         func(v *Visee) { v.Hs = 91 },
		"œil trop haut":        func(v *Visee) { v.HauteurOeil = 500 },
		"pression absurde":     func(v *Visee) { v.Pression = 500 },
		"température absurde":  func(v *Visee) { v.Temperature = 99 },
		"limbe inconnu":        func(v *Visee) { v.Limbe = "gauche" },
		"position hors bornes": func(v *Visee) { v.AvecPosition, v.Lat = true, 95 },
		"date hors plage":      func(v *Visee) { v.UTC = time.Date(1800, 1, 1, 0, 0, 0, 0, time.UTC) },
		"sous l'horizon":       func(v *Visee) { v.Hs = 0.01; v.HauteurOeil = 20 },
	}
	for nom, mod := range cas {
		v := base
		mod(&v)
		if _, err := ReductionVisee(v); err == nil {
			t.Errorf("%s : une erreur est attendue", nom)
		}
	}
}

func TestReductionViseeAvertissements(t *testing.T) {
	r := visee(t, func(v *Visee) { v.Hs = 5 })
	trouve := false
	for _, a := range r.Avertissements {
		if strings.Contains(a, "10°") {
			trouve = true
		}
	}
	if !trouve {
		t.Errorf("un avertissement sur les hauteurs < 10° est attendu : %v", r.Avertissements)
	}
	if math.IsNaN(r.Ho) {
		t.Error("Ho non défini")
	}
}
