package api_test

import (
	"math"
	"testing"
	"time"

	"navapi/internal/private_types"
	"navapi/sfa/api"
	"navapi/sfa/types"
)

// degParMilleNautique : angle (en degrés) couvert par un mille nautique sur un grand cercle.
const degParMilleNautique = 1.0 / private_types.EarthRadiusNM / private_types.DEG2RAD

func distanceMn(mn float64) types.Distance {
	return *types.NewDistance().SetAsMn(mn)
}

func capDeg(deg float64) types.Cap {
	return *types.NewCap().SetDeg(deg)
}

func TestDestinationCardinalDirections(t *testing.T) {
	const mn = 120.0
	deg := mn * degParMilleNautique

	for _, tc := range []struct {
		name     string
		cap      float64
		wantLat  float64
		wantLong float64
	}{
		{name: "nord", cap: 0, wantLat: deg, wantLong: 0},
		{name: "sud", cap: 180, wantLat: -deg, wantLong: 0},
		// À l'équateur, la route est un grand cercle : 1 mille = deg° de longitude.
		{name: "est", cap: 90, wantLat: 0, wantLong: deg},
		{name: "ouest", cap: 270, wantLat: 0, wantLong: -deg},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := api.Destination(positionForTest(t, "0", "0"), capDeg(tc.cap), distanceMn(mn))
			assertNear(t, got.Latitude().Deg(), tc.wantLat, 1e-9)
			assertNear(t, got.Longitude().Deg(), tc.wantLong, 1e-9)
		})
	}
}

func TestDestinationZeroDistanceReturnsStart(t *testing.T) {
	start := positionForTest(t, "48.8566N", "2.3522E")

	got := api.Destination(start, capDeg(123), distanceMn(0))

	assertNear(t, got.Latitude().Deg(), 48.8566, 1e-9)
	assertNear(t, got.Longitude().Deg(), 2.3522, 1e-9)
}

func TestDestinationSouthernAndWesternHemispheres(t *testing.T) {
	start := positionForTest(t, "33.9S", "18.4E")

	// Cap 225 (sud-ouest) : latitude plus au sud, longitude plus à l'ouest.
	got := api.Destination(start, capDeg(225), distanceMn(300))

	if got.Latitude().Deg() >= -33.9 {
		t.Errorf("latitude = %v, attendue plus au sud que -33.9", got.Latitude().Deg())
	}
	if got.Longitude().Deg() >= 18.4 {
		t.Errorf("longitude = %v, attendue plus à l'ouest que 18.4", got.Longitude().Deg())
	}
}

func TestDestinationIsConsistentWithLoxodromy(t *testing.T) {
	start := positionForTest(t, "48.8566N", "2.3522E")

	for _, tc := range []struct {
		cap float64
		mn  float64
	}{
		{cap: 10, mn: 200},
		{cap: 100, mn: 200},
		{cap: 200, mn: 350},
		{cap: 280, mn: 500},
	} {
		end := api.Destination(start, capDeg(tc.cap), distanceMn(tc.mn))
		res := api.CalculateNavigation(start, end).Loxo()

		assertNear(t, res.Distance().Mn(), tc.mn, 1e-6)
		assertNear(t, res.Cap().Deg(), tc.cap, 1e-6)
	}
}

func TestDestinationRoundTrip(t *testing.T) {
	start := positionForTest(t, "43.2965N", "5.3698E")

	out := api.Destination(start, capDeg(45), distanceMn(250))
	back := api.Destination(out, capDeg(225), distanceMn(250))

	assertNear(t, back.Latitude().Deg(), start.Latitude().Deg(), 1e-9)
	assertNear(t, back.Longitude().Deg(), start.Longitude().Deg(), 1e-9)
}

func TestDestinationNegativeDistanceGoesBackwards(t *testing.T) {
	start := positionForTest(t, "10N", "20E")

	forward := api.Destination(start, capDeg(300), distanceMn(-100))
	reverse := api.Destination(start, capDeg(120), distanceMn(100))

	assertNear(t, forward.Latitude().Deg(), reverse.Latitude().Deg(), 1e-9)
	assertNear(t, forward.Longitude().Deg(), reverse.Longitude().Deg(), 1e-9)
}

func TestDestinationCrossesAntimeridian(t *testing.T) {
	east := api.Destination(positionForTest(t, "0", "179E"), capDeg(90), distanceMn(120))
	assertNear(t, east.Longitude().Deg(), 179+120*degParMilleNautique-360, 1e-9)

	west := api.Destination(positionForTest(t, "0", "179W"), capDeg(270), distanceMn(120))
	assertNear(t, west.Longitude().Deg(), -179-120*degParMilleNautique+360, 1e-9)
}

func TestDestinationCrossesPole(t *testing.T) {
	// 89°N plein nord sur 120 Mn (~2°) : on passe le pôle et on redescend côté opposé.
	deg := 120 * degParMilleNautique
	start := positionForTest(t, "89N", "10E")

	got := api.Destination(start, capDeg(0), distanceMn(120))

	assertNear(t, got.Latitude().Deg(), 180-(89+deg), 1e-9)
	assertNear(t, got.Longitude().Deg(), -170, 1e-9)

	south := api.Destination(positionForTest(t, "89S", "10E"), capDeg(180), distanceMn(120))
	assertNear(t, south.Latitude().Deg(), -(180 - (89 + deg)), 1e-9)
	assertNear(t, south.Longitude().Deg(), -170, 1e-9)
}

func TestDestinationFromThePole(t *testing.T) {
	got := api.Destination(positionForTest(t, "90N", "0"), capDeg(180), distanceMn(60))

	assertNear(t, got.Latitude().Deg(), 90-60*degParMilleNautique, 1e-9)
	if math.IsNaN(got.Longitude().Deg()) {
		t.Error("la longitude ne devrait pas être NaN au pôle")
	}
}

func TestDestinationEastFromThePoleStaysAtPole(t *testing.T) {
	got := api.Destination(positionForTest(t, "90N", "0"), capDeg(90), distanceMn(60))

	assertNear(t, got.Latitude().Deg(), 90, 1e-9)
	assertNear(t, got.Longitude().Deg(), 0, 1e-9)
}

func TestNavigateFromUsesSpeedAndDuration(t *testing.T) {
	start := positionForTest(t, "0", "0")
	speed := *types.NewVitesse().SetAsKnots(10)

	// 10 noeuds pendant 6 heures = 60 milles vers le nord.
	got := api.NavigateFrom(start, capDeg(0), speed, 6*time.Hour)

	assertNear(t, got.Latitude().Deg(), 60*degParMilleNautique, 1e-9)
	assertNear(t, got.Longitude().Deg(), 0, 1e-9)

	res := api.CalculateNavigation(start, got).Loxo()
	assertNear(t, res.Distance().Mn(), 60, 1e-6)
}

func TestNavigateFromZeroSpeedOrDurationStaysInPlace(t *testing.T) {
	start := positionForTest(t, "12.5N", "45.25W")

	for name, got := range map[string]types.Position{
		"vitesse nulle": api.NavigateFrom(start, capDeg(90), *types.NewVitesse(), time.Hour),
		"durée nulle":   api.NavigateFrom(start, capDeg(90), *types.NewVitesse().SetAsKnots(12), 0),
	} {
		t.Run(name, func(t *testing.T) {
			assertNear(t, got.Latitude().Deg(), 12.5, 1e-9)
			assertNear(t, got.Longitude().Deg(), -45.25, 1e-9)
		})
	}
}
