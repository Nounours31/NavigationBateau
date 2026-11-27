package types_test

import (
	"encoding/json"
	"math"
	"navapi/internal/private_types"
	"navapi/sfa/types"
	"testing"
)

func TestCreateLongitudeFromString_Float(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double 01", Val: "E 15.23", Want: 15.23},
		{Name: "double 02", Val: "E15.23", Want: 15.23},
		{Name: "double 03", Val: "15.23E", Want: 15.23},
		{Name: "double 04", Val: "15.23 E", Want: 15.23},
		{Name: "double 05", Val: " 15.23  ", Want: 15.23},

		{Name: "double 01", Val: "W 15.23", Want: -15.23},
		{Name: "double 02", Val: "W15.23", Want: -15.23},
		{Name: "double 03", Val: "15.23W", Want: -15.23},
		{Name: "double 04", Val: "15.23 W", Want: -15.23},
		{Name: "double 05", Val: " -15.23  ", Want: -15.23},

		{Name: "double 20", Val: "E 15.23°", Want: 15.23},
		{Name: "double 20", Val: "15.23°E", Want: 15.23},
		{Name: "double 20", Val: "15.23° E", Want: 15.23},
		{Name: "double 20", Val: "W 15.23°", Want: -15.23},
		{Name: "double 20", Val: "15.23°W", Want: -15.23},
		{Name: "double 20", Val: "15.23° W", Want: -15.23},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LongitudeFromString(unCas.Val)
			if !got.EqualsFromDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestCreateLongitudeFromString_DecimalDegree(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double dec 1", Val: "E 15°23.23", Want: 15.387166666666},
		{Name: "double dec 1", Val: "E 15°23.23'", Want: 15.387166666666},
		{Name: "double dec 1", Val: "15°23.23E", Want: 15.387166666666},
		{Name: "double dec 1", Val: "15°23.23'E", Want: 15.387166666666},
		{Name: "double dec 11", Val: "W 15°23.23", Want: -15.3871666666663},
		{Name: "double dec 11", Val: "W 15°23.23'", Want: -15.387166666666},
		{Name: "double dec 11", Val: "15°23.23W", Want: -15.387166666666},
		{Name: "double dec 11", Val: "15°23.23'W", Want: -15.387166666666},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LongitudeFromString(unCas.Val)
			if !got.EqualsFromDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestCreateLongitudeFromString_DecimalDegreMinute(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double dec dec 01", Val: `E 15°23'05.05`, Want: 15.3847361111111},
		{Name: "double dec dec 02", Val: `E 15°23'05.05"`, Want: 15.3847361111111},
		{Name: "double dec dec 01", Val: `15°23'05.05E`, Want: 15.3847361111111},
		{Name: "double dec dec 02", Val: `15°23'05.05"E`, Want: 15.3847361111111},

		{Name: "double dec dec 01", Val: `W 15°23'05.05`, Want: -15.3847361111111},
		{Name: "double dec dec 02", Val: `W 15°23'05.05"`, Want: -15.3847361111111},
		{Name: "double dec dec 01", Val: `15°23'05.05W`, Want: -15.3847361111111},
		{Name: "double dec dec 02", Val: `15°23'05.05"W`, Want: -15.3847361111111},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LongitudeFromString(unCas.Val)
			if !got.EqualsFromDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestLongitudeEqualsFromDeg(t *testing.T) {
	longitude, err := types.LongitudeFromString("15.25E")
	if err != nil {
		t.Fatal(err)
	}
	if !longitude.EqualsFromDeg(15.25) {
		t.Error("le cap longitude devrait être égal à 15.25°")
	}
	if longitude.EqualsFromDeg(20) {
		t.Error("la longitude ne devrait pas être égale à 20°")
	}
}

func TestLongitudeBoundariesAndDirection(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  float64
	}{
		{input: "0", want: 0},
		{input: "180E", want: 180},
		{input: "180W", want: -180},
		{input: "15.25W", want: -15.25},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := types.LongitudeFromString(tc.input)
			if err != nil {
				t.Fatalf("LongitudeFromString(%q) : %v", tc.input, err)
			}
			assertCoordinateNear(t, got.Deg(), tc.want)
		})
	}
}

func TestLongitudeStringAndAccessors(t *testing.T) {
	east, err := types.LongitudeFromString("15.25E")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := east.String(), "15.25° (E 15.25° [E 15°15.00'] (E 15°15'0.00\"))"; got != want {
		t.Errorf("String() = %q, attendu %q", got, want)
	}
	if east.Sens().Value() != 1 {
		t.Errorf("Sens().Value() = %v, attendu 1", east.Sens().Value())
	}
	assertCoordinateNear(t, east.Angle().Deg(), 15.25)
	assertCoordinateNear(t, east.Rad(), 15.25*private_types.DEG2RAD)

	west, err := types.LongitudeFromString("15.25W")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := west.String(), "-15.25° (W 15.25° [W 15°15.00'] (W 15°15'0.00\"))"; got != want {
		t.Errorf("String() = %q, attendu %q", got, want)
	}
	if west.Sens().Value() != -1 {
		t.Errorf("Sens().Value() = %v, attendu -1", west.Sens().Value())
	}
	assertCoordinateNear(t, west.Deg(), -15.25)
	assertCoordinateNear(t, west.Rad(), -15.25*private_types.DEG2RAD)
}

func TestLongitudeRadAtAntimeridian(t *testing.T) {
	lon, err := types.LongitudeFromString("180E")
	if err != nil {
		t.Fatal(err)
	}
	assertCoordinateNear(t, lon.Rad(), math.Pi)
}

func TestLongitudeSetDegAndSetSec(t *testing.T) {
	lon := types.NewLongitude()
	if lon.SetDeg(10) != lon {
		t.Error("SetDeg() devrait retourner la longitude (chaînage)")
	}
	assertCoordinateNear(t, lon.Deg(), 10)

	lon.SetDeg(2)
	assertCoordinateNear(t, lon.Deg(), 2)

	lon.SetSens(types.W)
	assertCoordinateNear(t, lon.Deg(), -2)
}

func TestLongitudeSetAngle(t *testing.T) {
	lon := types.NewLongitude()
	if lon.SetAngle(private_types.NewAngle().SetDeg(30)) != lon {
		t.Error("SetAngle() devrait retourner la longitude (chaînage)")
	}
	assertCoordinateNear(t, lon.Deg(), 30)
}

func TestLongitudeFromStringOuestAlias(t *testing.T) {
	// "O" (Ouest) est accepté comme synonyme de "W".
	for _, input := range []string{"O 15", "O15", "15O", "15 O", "o15"} {
		t.Run(input, func(t *testing.T) {
			got, err := types.LongitudeFromString(input)
			if err != nil {
				t.Fatalf("LongitudeFromString(%q) : %v", input, err)
			}
			assertCoordinateNear(t, got.Deg(), -15)
		})
	}
}

func TestLongitudeFromStringErrors(t *testing.T) {
	for _, input := range []string{
		"1.2.3",  // angle illisible
		"181",    // > 180°
		"-181",   // > 180° en négatif
		"-15E",   // signe + sens
		"E15W",   // sens avant et après
		"W 15 E", // sens avant et après
		"W -15",  // sens + signe
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := types.LongitudeFromString(input); err == nil {
				t.Errorf("LongitudeFromString(%q) devrait retourner une erreur", input)
			}
		})
	}
}

func TestLongitudeMarshalJSON(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  string
	}{
		{input: "2.25E", want: "2.25"},
		{input: "15.5W", want: "-15.5"},
		{input: "0", want: "0"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			lon, err := types.LongitudeFromString(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(lon)
			if err != nil {
				t.Fatalf("MarshalJSON() : %v", err)
			}
			if string(data) != tc.want {
				t.Errorf("JSON = %s, attendu %s", data, tc.want)
			}
		})
	}
}

func TestLongitudeMarshalJSONUninitialized(t *testing.T) {
	if _, err := json.Marshal(types.Longitude{}); err == nil {
		t.Error("MarshalJSON() d'une longitude non initialisée devrait retourner une erreur")
	}
}

func TestLongitudeUnmarshalJSON(t *testing.T) {
	var lon types.Longitude
	if err := json.Unmarshal([]byte("-15.5"), &lon); err != nil {
		t.Fatalf("UnmarshalJSON() : %v", err)
	}
	assertCoordinateNear(t, lon.Deg(), -15.5)
}

func TestLongitudeUnmarshalJSONErrors(t *testing.T) {
	for _, input := range []string{
		`"abc"`, // pas un nombre
		`181`,   // hors limites
		`-181`,  // hors limites
	} {
		t.Run(input, func(t *testing.T) {
			var lon types.Longitude
			if err := json.Unmarshal([]byte(input), &lon); err == nil {
				t.Errorf("UnmarshalJSON(%s) devrait retourner une erreur", input)
			}
		})
	}
}
