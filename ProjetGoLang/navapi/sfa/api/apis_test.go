package api_test

import (
	"math"
	"testing"

	"navapi/sfa/api"
	"navapi/sfa/types"
)

func positionForTest(t *testing.T, lat, lon string) types.Position {
	t.Helper()

	latitude, err := types.LatitudeFromString(lat)
	if err != nil {
		t.Fatalf("LatitudeFromString(%q) : %v", lat, err)
	}

	longitude, err := types.LongitudeFromString(lon)
	if err != nil {
		t.Fatalf("LongitudeFromString(%q) : %v", lon, err)
	}

	return *types.NewPosition(latitude, longitude)
}

func assertNear(t *testing.T, got, want, tolerance float64) {
	t.Helper()
	if math.IsNaN(got) || math.IsInf(got, 0) || math.Abs(got-want) > tolerance {
		t.Errorf("valeur = %v, attendu %v (tolérance %v)", got, want, tolerance)
	}
}

func TestDistanceLoxoDromiqueSamePosition(t *testing.T) {
	position := positionForTest(t, "0", "0")

	x := api.CalculateNavigation(position, position)
	assertNear(t, x.Loxo().Distance().Km(), 0, 1e-9)
}

func TestDistanceLoxoDromiqueOneDegreeAtEquator(t *testing.T) {
	start := positionForTest(t, "0", "0")
	end := positionForTest(t, "0", "1")

	x := api.CalculateNavigation(start, end)

	// Distance d'un degré de longitude à l'équateur, en kilomètres.
	assertNear(t, x.Loxo().Distance().Km(), 111.1949266, 1e-3)
}

func TestDistanceLoxoDromiqueIsSymmetric(t *testing.T) {
	first := positionForTest(t, "48.8566N", "2.3522E")
	second := positionForTest(t, "45.7640N", "4.8357E")

	forward := api.CalculateNavigation(first, second)
	reverse := api.CalculateNavigation(second, first)

	assertNear(t, forward.Loxo().Distance().Km(), reverse.Loxo().Distance().Km(), 1e-9)
}

func almostEqual(a, b, tolerance float64) bool {
	return math.Abs(a-b) <= tolerance
}

func TestCalculateNavigation_ParisNewYork(t *testing.T) {
	paris := positionForTest(t, "49.0097N", "2.5479E")
	newYork := positionForTest(t, "40.6413N", "73.7781W")

	res := api.CalculateNavigation(paris, newYork)

	// Distances attendues (~5837 km ortho vs ~6057 km loxo)
	if !almostEqual(res.Ortho().Distance().Km(), 5833.2, 2.0) {
		t.Errorf("OrthoDistanceKm = %.2f, attendu ~5837.2", res.Ortho().Distance().Km())
	}
	if !almostEqual(res.Loxo().Distance().Km(), 6075, 2.0) {
		t.Errorf("LoxoDistanceKm = %.2f, attendu ~6057.5", res.Loxo().Distance().Km())
	}
	if res.Ortho().Distance().Km() >= res.Loxo().Distance().Km() {
		t.Errorf("L'orthodromie doit toujours être plus courte que la loxodromie")
	}

	// Caps
	if !almostEqual(res.Ortho().InitialCap().Deg(), 291.7, 0.5) {
		t.Errorf("OrthoInitialCap = %.2f°, attendu ~291.7°", res.Ortho().InitialCap().Deg())
	}
	if !almostEqual(res.Loxo().Cap().Deg(), 261, 1) {
		t.Errorf("LoxoCap = %.2f°, attendu ~260.4°", res.Loxo().Cap().Deg())
	}

	// Vertex (doit culminer vers 52.3°N au-dessus de l'Atlantique Nord)
	vertex := res.Ortho().Vertex()
	if !almostEqual(vertex.Latitude().Deg(), 52.3, 0.5) {
		t.Errorf("Vertex.Lat = %.2f°, attendu ~52.3°", vertex.Latitude().Deg())
	}

	// Vérification des 3 points intermédiaires
	waypoints := res.Ortho().Waypoints()
	if len(waypoints) != 3 {
		t.Fatalf("Nombre de waypoints = %d, attendu 3", len(waypoints))
	}

	// Le point médian (50%) doit avoir une latitude supérieure à Paris et NY
	mid := waypoints[1]
	if mid.Latitude().Deg() <= paris.Latitude().Deg() || mid.Latitude().Deg() <= newYork.Latitude().Deg() {
		t.Errorf("Le point médian (Lat %.2f) devrait remonter plus au nord que Paris et NY", mid.Latitude().Deg())
	}

	// La somme des distances des 4 segments doit égaler la distance orthodromique totale
	pts := append([]types.Position{paris}, waypoints...)
	pts = append(pts, newYork)
	var sumSegments float64
	for i := 0; i < len(pts)-1; i++ {
		seg := api.CalculateNavigation(pts[i], pts[i+1])
		sumSegments += seg.Ortho().Distance().Km()
	}
	if !almostEqual(sumSegments, res.Ortho().Distance().Km(), 0.01) {
		t.Errorf("Somme des segments = %.4f km, attendu %.4f km", sumSegments, res.Ortho().Distance().Km())
	}
}

func TestCalculateNavigation_AlongEquator(t *testing.T) {
	p1 := positionForTest(t, "0", "0")
	p2 := positionForTest(t, "0", "10")

	res := api.CalculateNavigation(p1, p2)

	// Sur l'équateur, orthodromie == loxodromie (10° * 60 NM = 600 NM)
	if !almostEqual(res.Ortho().Distance().Mn(), 600.0, 1.0) {
		t.Errorf("OrthoDistanceNM = %.2f, attendu 600.0", res.Ortho().Distance().Mn())
	}
	if !almostEqual(res.Ortho().Distance().Km(), res.Loxo().Distance().Km(), 0.01) {
		t.Errorf("Sur l'équateur, ortho (%.2f) et loxo (%.2f) doivent être égales", res.Ortho().Distance().Km(), res.Loxo().Distance().Km())
	}
	if !almostEqual(res.Ortho().InitialCap().Deg(), 90.0, 0.01) || !almostEqual(res.Loxo().Cap().Deg(), 90.0, 0.01) {
		t.Errorf("Caps attendus à 90.0°, obtenu ortho=%.2f° loxo=%.2f°", res.Ortho().InitialCap().Deg(), res.Loxo().Cap().Deg())
	}

	// Le point médian doit être à (0°, 5°)
	mid := res.Ortho().Waypoints()[1]
	if !almostEqual(mid.Latitude().Deg(), 0.0, 1e-6) || !almostEqual(mid.Longitude().Deg(), 5.0, 1e-6) {
		t.Errorf("Point médian = (%.4f, %.4f), attendu (0.0, 5.0)", mid.Latitude().Deg(), mid.Longitude().Deg())
	}
}

func TestCalculateNavigation_MeridianNorth(t *testing.T) {
	p1 := positionForTest(t, "10N", "20E")
	p2 := positionForTest(t, "50N", "20E")

	res := api.CalculateNavigation(p1, p2)

	// Route plein Nord : cap = 0°, vertex au Pôle Nord (90°N)
	if !almostEqual(res.Ortho().InitialCap().Deg(), 0.0, 0.01) {
		t.Errorf("OrthoInitialCap = %.2f°, attendu 0.0°", res.Ortho().InitialCap().Deg())
	}
	if !almostEqual(res.Ortho().Vertex().Latitude().Deg(), 90.0, 0.01) {
		t.Errorf("Vertex.Lat = %.2f°, attendu 90.0°", res.Ortho().Vertex().Latitude().Deg())
	}
	// Waypoints attendus à 20°N, 30°N, 40°N
	expectedLats := []float64{20.0, 30.0, 40.0}
	for i, wp := range res.Ortho().Waypoints() {
		if !almostEqual(wp.Latitude().Deg(), expectedLats[i], 1e-5) || !almostEqual(wp.Longitude().Deg(), 20.0, 1e-5) {
			t.Errorf("Waypoint %d = (%.4f, %.4f), attendu (%.1f, 20.0)", i, wp.Latitude().Deg(), wp.Longitude().Deg(), expectedLats[i])
		}
	}
}

func TestCalculateNavigation_AntimeridianCrossing(t *testing.T) {
	// Traversée de l'antiméridien (175°E -> 175°W = 10° d'écart)
	p1 := positionForTest(t, "0", "175E")
	p2 := positionForTest(t, "0", "175W")

	res := api.CalculateNavigation(p1, p2)

	if !almostEqual(res.Ortho().Distance().Mn(), 600.0, 1.0) {
		t.Errorf("Distance antiméridien = %.2f NM, attendu 600.0 NM", res.Ortho().Distance().Mn())
	}
	// Le point médian (50%) doit tomber pile sur l'antiméridien (±180°)
	mid := res.Ortho().Waypoints()[1]
	if !almostEqual(math.Abs(mid.Longitude().Deg()), 180.0, 1e-5) {
		t.Errorf("Longitude médiane = %.4f°, attendu ±180.0°", mid.Longitude().Deg())
	}
}

func TestCalculateNavigation_SamePoint(t *testing.T) {
	p := positionForTest(t, "45N", "5E")
	res := api.CalculateNavigation(p, p)

	if res.Ortho().Distance().Km() != 0 || res.Loxo().Distance().Km() != 0 {
		t.Errorf("Distance attendue à 0 pour deux points identiques")
	}
	for i, wp := range res.Ortho().Waypoints() {
		if wp != p {
			t.Errorf("Waypoint %d = %v, attendu %v", i, wp, p)
		}
	}
}
