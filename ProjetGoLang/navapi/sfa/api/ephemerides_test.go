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

func TestEtoilesHO249FiltreLesHauteursEtExclutPolaris(t *testing.T) {
	utc := time.Date(2025, time.March, 20, 0, 0, 0, 0, time.UTC)
	etoiles, err := EtoilesHO249(0, 0, utc)
	if err != nil {
		t.Fatal(err)
	}
	if len(etoiles) == 0 {
		t.Fatal("au moins une étoile HO 249 devrait être proposée")
	}
	if len(etoiles) > ho249MaxStars {
		t.Fatalf("%d étoiles proposées, maximum attendu : %d", len(etoiles), ho249MaxStars)
	}

	precedent := -1.0
	for _, etoile := range etoiles {
		if etoile.Corps.Type != TypeEtoile || etoile.Corps.Numero < 1 || etoile.Corps.Numero > 57 {
			t.Errorf("corps non sélectionné dans la réponse : %+v", etoile.Corps)
		}
		if etoile.Hc < ho249HcMinimum || etoile.Hc > ho249HcMaximum {
			t.Errorf("%s proposée avec Hc=%.3f hors de la plage 15°–65°", etoile.Corps.Nom, etoile.Hc)
		}
		if etoile.Zn < precedent {
			t.Errorf("les étoiles ne sont pas triées par Zn : %.3f après %.3f", etoile.Zn, precedent)
		}
		precedent = etoile.Zn
	}
}

func TestEtoilesHO249RejettePositionInvalide(t *testing.T) {
	utc := time.Date(2025, time.March, 20, 0, 0, 0, 0, time.UTC)
	for _, position := range []struct {
		lat, lon float64
	}{
		{91, 0},
		{0, 181},
		{math.NaN(), 0},
		{0, math.Inf(1)},
	} {
		if _, err := EtoilesHO249(position.lat, position.lon, utc); err == nil {
			t.Errorf("EtoilesHO249(%v, %v) devrait renvoyer une erreur", position.lat, position.lon)
		}
	}
	if _, err := EtoilesHO249(0, 0, time.Date(2200, time.March, 20, 0, 0, 0, 0, time.UTC)); err == nil {
		t.Error("une date hors de la plage des éphémérides devrait renvoyer une erreur")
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

func TestEphemeridesReferenceUSNO(t *testing.T) {
	// Références de l'API USNO Celestial Navigation Data (UT1), position 45°N, 5°E.
	// https://aa.usno.navy.mil/api/celnav
	utcMatin := time.Date(2026, 12, 2, 7, 25, 22, 0, time.UTC)
	utcApresMidi := time.Date(2026, 12, 2, 16, 0, 0, 0, time.UTC)
	tests := []struct {
		id                    string
		utc                   time.Time
		gha, dec, hc, zn, tol float64
	}{
		{"soleil", utcMatin, 294.013017, -21.96541, 3.070614, 125.689069, 0.05},
		{"lune", utcMatin, 9.811423, 0.465894, 43.577764, 200.662713, 0.05},
		{"venus", utcMatin, 335.193993, -9.516453, 32.630289, 156.621605, 0.05},
		{"mars", utcMatin, 27.24858, 12.804412, 47.720271, 230.662726, 0.05},
		{"jupiter", utcMatin, 33.162802, 13.326212, 44.747422, 237.84233, 0.05},
		// Le modèle simplifié de Saturne s'écarte ici d'environ 5' en azimut.
		{"saturne", utcApresMidi, 303.15241, 0.800071, 26.52896, 118.498889, 0.1},
		{"arcturus", utcMatin, 328.281149, 19.040956, 55.866853, 130.761059, 0.02},
		{"polaris", utcMatin, 135.237628, 89.37952, 44.521676, 359.443382, 0.02},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			c, ok := CorpsParID(tt.id)
			if !ok {
				t.Fatalf("astre absent du catalogue : %s", tt.id)
			}
			e, err := Ephemerides(c, tt.utc)
			if err != nil {
				t.Fatal(err)
			}
			_, hc, zn := HauteurAzimut(45, 5, e)
			proche(t, "GHA", e.GHA, tt.gha, tt.tol)
			proche(t, "déclinaison", e.Dec, tt.dec, tt.tol)
			proche(t, "Hc", hc, tt.hc, tt.tol)
			proche(t, "Zn", zn, tt.zn, tt.tol)
		})
	}
}

func TestSoleilUSNOHeureParHeureEtSaisons(t *testing.T) {
	// Références USNO pour 24 heures au solstice d'été à 66,56°N, puis à midi
	// aux équinoxes et solstices à 45°N, toujours à 5°E.
	// Les dates des saisons viennent de https://aa.usno.navy.mil/api/seasons?year=2026
	// L'USNO utilise UT1; les instants Go sont en UTC, avec une tolérance de 0,02°.
	tests := []struct {
		nom, date, heure string
		lat              float64
		gha, dec, hc, zn float64
	}{
		{"solstice_juin_00h", "2026-06-21", "00:00", 66.56, 179.572878, 23.437521, 0.064087, 4.194887},
		{"solstice_juin_01h", "2026-06-21", "01:00", 66.56, 194.570600, 23.437614, 1.205752, 17.902565},
		{"solstice_juin_02h", "2026-06-21", "02:00", 66.56, 209.568322, 23.437696, 3.692108, 31.443520},
		{"solstice_juin_03h", "2026-06-21", "03:00", 66.56, 224.566044, 23.437765, 7.366821, 44.762186},
		{"solstice_juin_04h", "2026-06-21", "04:00", 66.56, 239.563767, 23.437823, 12.015358, 57.899015},
		{"solstice_juin_05h", "2026-06-21", "05:00", 66.56, 254.561490, 23.437868, 17.385880, 70.997375},
		{"solstice_juin_06h", "2026-06-21", "06:00", 66.56, 269.559213, 23.437901, 23.200010, 84.298641},
		{"solstice_juin_07h", "2026-06-21", "07:00", 66.56, 284.556937, 23.437923, 29.150272, 98.133242},
		{"solstice_juin_08h", "2026-06-21", "08:00", 66.56, 299.554661, 23.437932, 34.885497, 112.902276},
		{"solstice_juin_09h", "2026-06-21", "09:00", 66.56, 314.552385, 23.437930, 39.991322, 129.021273},
		{"solstice_juin_10h", "2026-06-21", "10:00", 66.56, 329.550110, 23.437915, 43.986028, 146.772479},
		{"solstice_juin_11h", "2026-06-21", "11:00", 66.56, 344.547836, 23.437889, 46.372645, 166.040335},
		{"solstice_juin_12h", "2026-06-21", "12:00", 66.56, 359.545561, 23.437851, 46.781715, 186.095408},
		{"solstice_juin_13h", "2026-06-21", "13:00", 66.56, 14.543287, 23.437800, 45.143157, 205.794012},
		{"solstice_juin_14h", "2026-06-21", "14:00", 66.56, 29.541014, 23.437738, 41.725328, 224.188199},
		{"solstice_juin_15h", "2026-06-21", "15:00", 66.56, 44.538741, 23.437664, 36.996612, 240.931515},
		{"solstice_juin_16h", "2026-06-21", "16:00", 66.56, 59.536468, 23.437577, 31.455728, 256.185327},
		{"solstice_juin_17h", "2026-06-21", "17:00", 66.56, 74.534196, 23.437479, 25.545068, 270.337292},
		{"solstice_juin_18h", "2026-06-21", "18:00", 66.56, 89.531924, 23.437369, 19.638550, 283.804608},
		{"solstice_juin_19h", "2026-06-21", "19:00", 66.56, 104.529653, 23.437247, 14.058595, 296.948892},
		{"solstice_juin_20h", "2026-06-21", "20:00", 66.56, 119.527382, 23.437113, 9.093992, 310.047869},
		{"solstice_juin_21h", "2026-06-21", "21:00", 66.56, 134.525112, 23.436966, 5.007600, 323.284397},
		{"solstice_juin_22h", "2026-06-21", "22:00", 66.56, 149.522842, 23.436808, 2.030712, 336.739547},
		{"solstice_juin_23h", "2026-06-21", "23:00", 66.56, 164.520573, 23.436638, 0.345435, 350.393519},
		{"equinoxe_mars", "2026-03-20", "12:00", 45, 358.140786, -0.045442, 44.868627, 184.433796},
		{"solstice_juin_45n", "2026-06-21", "12:00", 45, 359.545561, 23.437851, 68.121917, 191.252485},
		{"equinoxe_septembre", "2026-09-23", "12:00", 45, 1.906845, -0.193181, 44.393894, 189.688703},
		{"solstice_decembre", "2026-12-21", "12:00", 45, 0.483716, -23.436888, 21.380304, 185.402898},
	}

	soleil, ok := CorpsParID("soleil")
	if !ok {
		t.Fatal("Soleil absent du catalogue")
	}
	for _, tt := range tests {
		t.Run(tt.nom, func(t *testing.T) {
			utc, err := time.Parse("2006-01-02 15:04", tt.date+" "+tt.heure)
			if err != nil {
				t.Fatal(err)
			}
			e, err := Ephemerides(soleil, utc)
			if err != nil {
				t.Fatal(err)
			}
			_, hc, zn := HauteurAzimut(tt.lat, 5, e)
			proche(t, "GHA", ephNorm180(e.GHA-tt.gha), 0, 0.02)
			proche(t, "déclinaison", e.Dec, tt.dec, 0.02)
			proche(t, "Hc", hc, tt.hc, 0.02)
			proche(t, "Zn", ephNorm180(zn-tt.zn), 0, 0.02)
		})
	}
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
