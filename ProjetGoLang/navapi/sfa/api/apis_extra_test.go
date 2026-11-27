package api_test

import (
	"math"
	"testing"

	"navapi/sfa/api"
)

// capDiff retourne l'écart angulaire minimal (en degrés) entre deux caps.
func capDiff(a, b float64) float64 {
	d := math.Mod(math.Abs(a-b), 360)
	if d > 180 {
		d = 360 - d
	}
	return d
}

func TestIntermediatePointsNonPositiveCountReturnsNil(t *testing.T) {
	p1 := positionForTest(t, "10N", "20E")
	p2 := positionForTest(t, "50N", "20E")

	for _, count := range []int{0, -1, -10} {
		if got := api.IntermediatePoints(p1, p2, count); got != nil {
			t.Errorf("IntermediatePoints(count=%d) = %v, attendu nil", count, got)
		}
	}
}

func TestIntermediatePointsCount(t *testing.T) {
	p1 := positionForTest(t, "10N", "20E")
	p2 := positionForTest(t, "50N", "20E")

	for _, count := range []int{1, 3, 7} {
		if got := api.IntermediatePoints(p1, p2, count); len(got) != count {
			t.Errorf("len(IntermediatePoints(count=%d)) = %d", count, len(got))
		}
	}
}

func TestOrthoFinalCap(t *testing.T) {
	for _, tc := range []struct {
		name     string
		from, to [2]string
		want     float64
	}{
		{name: "est sur l'équateur", from: [2]string{"0", "0"}, to: [2]string{"0", "10E"}, want: 90},
		{name: "ouest sur l'équateur", from: [2]string{"0", "0"}, to: [2]string{"0", "10W"}, want: 270},
		{name: "plein nord", from: [2]string{"10N", "20E"}, to: [2]string{"50N", "20E"}, want: 0},
		{name: "plein sud", from: [2]string{"50N", "20E"}, to: [2]string{"10N", "20E"}, want: 180},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from := positionForTest(t, tc.from[0], tc.from[1])
			to := positionForTest(t, tc.to[0], tc.to[1])

			got := api.CalculateNavigation(from, to).Ortho().FinalCap().Deg()
			if capDiff(got, tc.want) > 1e-6 {
				t.Errorf("FinalCap = %v°, attendu %v°", got, tc.want)
			}
		})
	}
}

func TestOrthoFinalCapIsReverseOfReturnInitialCap(t *testing.T) {
	paris := positionForTest(t, "49.0097N", "2.5479E")
	newYork := positionForTest(t, "40.6413N", "73.7781W")

	final := api.CalculateNavigation(paris, newYork).Ortho().FinalCap().Deg()
	backInitial := api.CalculateNavigation(newYork, paris).Ortho().InitialCap().Deg()

	// Le cap d'arrivée de l'aller est l'opposé du cap initial du retour.
	if capDiff(final, backInitial+180) > 1e-6 {
		t.Errorf("FinalCap = %v°, attendu %v° (retour %v° + 180°)", final, math.Mod(backInitial+180, 360), backInitial)
	}
}

func TestVertexSouthernHemisphere(t *testing.T) {
	// Cap sud-est depuis 10°S vers 50°S : le vertex est dans l'hémisphère sud,
	// plus au sud que le point d'arrivée.
	res := api.CalculateNavigation(positionForTest(t, "10S", "0"), positionForTest(t, "50S", "60E"))

	if lat := res.Ortho().Vertex().Latitude().Deg(); lat >= -50 {
		t.Errorf("Vertex.Lat = %v°, attendu < -50°", lat)
	}
}

func TestVertexDueEastFromSouthernHemisphere(t *testing.T) {
	// Cap initial plein est depuis 45°S : le point de départ est lui-même le vertex.
	for _, lon := range []string{"90E", "90W"} {
		t.Run(lon, func(t *testing.T) {
			res := api.CalculateNavigation(positionForTest(t, "45S", "0"), positionForTest(t, "0", lon))

			assertNear(t, res.Ortho().Vertex().Latitude().Deg(), -45, 1e-6)
		})
	}
}
