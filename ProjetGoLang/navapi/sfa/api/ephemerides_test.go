package api

import (
	"math"
	"testing"
	"time"
)

func proche(t *testing.T, nom string, obtenu, attendu, tolerance float64) {
	t.Helper()
	if math.IsNaN(obtenu) || math.Abs(obtenu-attendu) > tolerance {
		t.Errorf("%s : obtenu %.6f, attendu %.6f (tolérance %.6f)", nom, obtenu, attendu, tolerance)
	}
}

func TestCatalogueContient64Corps(t *testing.T) {
	corps := ListeCorps()
	if len(corps) != 64 {
		t.Fatalf("64 corps attendus, obtenu %d", len(corps))
	}
	vus := map[string]bool{}
	etoiles := 0
	for _, c := range corps {
		if vus[c.ID] {
			t.Errorf("identifiant en double : %s", c.ID)
		}
		vus[c.ID] = true
		if c.Type == TypeEtoile {
			etoiles++
		}
	}
	if etoiles != 58 { // 57 étoiles de l'almanach + Polaris
		t.Errorf("58 étoiles attendues, obtenu %d", etoiles)
	}
	if _, ok := CorpsParID("SIRIUS"); !ok {
		t.Error("CorpsParID doit ignorer la casse")
	}
	if _, ok := CorpsParID("inconnu"); ok {
		t.Error("un corps inconnu ne doit pas être trouvé")
	}
}

// Meeus, « Astronomical Algorithms », exemple 47.a : Lune le 12/04/1992 à 0 h TD.
func TestLuneMeeus47a(t *testing.T) {
	tt := (2448724.5 - ephJ2000) / 36525
	lon, lat, dist := ephLune(tt)
	proche(t, "longitude", lon, 133.162655, 0.0005)
	proche(t, "latitude", lat, -3.229126, 0.0005)
	proche(t, "distance km", dist, 368409.7, 5)
}

// Meeus, exemple 25.b (haute précision, VSOP87) : Soleil le 13/10/1992 à 0 h TD.
func TestSoleilMeeus25b(t *testing.T) {
	tt := (2448908.5 - ephJ2000) / 36525
	lon, rayon := ephSoleil(tt)
	proche(t, "longitude vraie FK5", lon, 199.907347, 0.0001)
	proche(t, "rayon vecteur", rayon, 0.99760775, 0.00001)
	tm := ephTemps{jdUT: 2448908.5, jdTT: 2448908.5, t: tt}
	p := ephCalculer(Corps{Type: TypeSoleil}, tm)
	proche(t, "ascension droite", p.ra, 198.378178, 0.0002)
	proche(t, "déclinaison", p.dec, -7.783871, 0.0002)
}

// Meeus, exemple 23.a : θ Persei, position apparente le 13/11/2028 (précession, mouvement
// propre, nutation, aberration).
func TestEtoileMeeus23a(t *testing.T) {
	c := etoile(0, "theta-per", "θ Persei", "", 0, 2, 44, 11.986, 1, 49, 13, 42.48, 0, -89.5)
	c.pmRA = 0.03425 * 15 * 1000 * ephCos(c.dec) // 0,03425 s/an
	jde := 2462088.69
	tm := ephTemps{jdUT: jde, jdTT: jde, t: (jde - ephJ2000) / 36525}
	p := ephCalculer(c, tm)
	proche(t, "ascension droite", p.ra, 41.559958, 0.0005) // 2 h 46 min 14,39 s
	proche(t, "déclinaison", p.dec, 49.352069, 0.0005)     // +49° 21' 07,45"
}

// Capture d'écran de référence : Soleil le 02/12/2026 à 07:25:22 UTC, longitude 5,02°E.
func TestSoleilReference(t *testing.T) {
	c, _ := CorpsParID("soleil")
	e, err := Ephemerides(c, time.Date(2026, 12, 2, 7, 25, 22, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	proche(t, "GHA", e.GHA, 294.01, 0.02)
	proche(t, "LHA", e.LHA(5.02), 299.03, 0.02)
	proche(t, "Dec", e.Dec, -21.97, 0.02)
	proche(t, "GHA Aries", e.GHAAries, 182.50, 0.02)
	proche(t, "LHA Aries", e.LHAAries(5.02), 187.52, 0.02)
	proche(t, "SD (')", e.SD, 16.2, 0.1)
	proche(t, "EqT (s)", e.EqT, 641, 3)
	proche(t, "d (')", e.D, 0.4, 0.1)
	proche(t, "HP (')", e.HP, 0.1, 0.05)
}

// Meeus, exemple 33.a : Vénus le 20/12/1992 à 0 h TD. Les éléments de Standish donnent
// une précision de l'ordre de la minute d'arc : tolérance 0,005° (0,3')
func TestVenusMeeus33a(t *testing.T) {
	jde := 2448976.5
	tm := ephTemps{jdUT: jde, jdTT: jde, t: (jde - ephJ2000) / 36525}
	c, _ := CorpsParID("venus")
	p := ephCalculer(c, tm)
	t.Logf("écart Vénus : RA %.3f', Dec %.3f'", (p.ra-316.17273)*60, (p.dec+18.88801)*60)
	proche(t, "ascension droite", p.ra, 316.17273, 0.005) // 21 h 04 min 41,454 s
	proche(t, "déclinaison", p.dec, -18.88801, 0.005)     // -18° 53' 16,84"
	proche(t, "distance UA", p.distance, 0.910845, 0.001)
}

// Jupiter est à l'opposition le 10/01/2026 : ascension droite opposée à celle du Soleil.
func TestJupiterOpposition2026(t *testing.T) {
	utc := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	jup, _ := CorpsParID("jupiter")
	sol, _ := CorpsParID("soleil")
	ej, _ := Ephemerides(jup, utc)
	es, _ := Ephemerides(sol, utc)
	proche(t, "élongation", ephNorm180(ej.RA-es.RA-180), 0, 2)
}

func TestPlageDeDates(t *testing.T) {
	c, _ := CorpsParID("lune")
	if _, err := Ephemerides(c, time.Date(1850, 1, 1, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Error("une date hors plage doit être refusée")
	}
}

func TestTousLesCorpsDonnentDesValeursValides(t *testing.T) {
	utc := time.Date(2026, 12, 2, 7, 25, 22, 0, time.UTC)
	for _, c := range ListeCorps() {
		e, err := Ephemerides(c, utc)
		if err != nil {
			t.Fatalf("%s : %v", c.ID, err)
		}
		for nom, v := range map[string]float64{"GHA": e.GHA, "Dec": e.Dec, "SHA": e.SHA, "d": e.D} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				t.Errorf("%s : %s non défini", c.ID, nom)
			}
		}
		if e.GHA < 0 || e.GHA >= 360 || e.Dec < -90 || e.Dec > 90 {
			t.Errorf("%s : valeurs hors bornes GHA=%.3f Dec=%.3f", c.ID, e.GHA, e.Dec)
		}
	}
}

// Ordres de grandeur connus (décembre 2026) pour détecter une erreur grossière dans le catalogue.
func TestOrdresDeGrandeurEtoiles(t *testing.T) {
	utc := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)
	attendus := map[string][2]float64{ // SHA, Dec (tolérance 0,5°)
		"sirius":    {258.4, -16.75},
		"arcturus":  {145.8, 19.03},
		"vega":      {80.6, 38.8},
		"canopus":   {263.9, -52.7},
		"antares":   {112.3, -26.5},
		"aldebaran": {290.7, 16.6},
		"fomalhaut": {15.2, -29.5},
	}
	for id, v := range attendus {
		c, _ := CorpsParID(id)
		e, err := Ephemerides(c, utc)
		if err != nil {
			t.Fatal(err)
		}
		proche(t, id+" SHA", ephNorm180(e.SHA-v[0]), 0, 0.6)
		proche(t, id+" Dec", e.Dec, v[1], 0.3)
	}
}
