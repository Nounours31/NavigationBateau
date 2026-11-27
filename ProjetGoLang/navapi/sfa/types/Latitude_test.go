package types_test

import (
	"encoding/json"
	"navapi/internal/private_types"
	"navapi/sfa/types"
	"testing"
)

func TestCreateLatitudeFromString_Float(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double 01", Val: "N 15.23", Want: 15.23},
		{Name: "double 02", Val: "N15.23", Want: 15.23},
		{Name: "double 03", Val: "15.23N", Want: 15.23},
		{Name: "double 04", Val: "15.23 N", Want: 15.23},
		{Name: "double 05", Val: " 15.23  ", Want: 15.23},

		{Name: "double 01", Val: "S 15.23", Want: -15.23},
		{Name: "double 02", Val: "S15.23", Want: -15.23},
		{Name: "double 03", Val: "15.23S", Want: -15.23},
		{Name: "double 04", Val: "15.23 S", Want: -15.23},
		{Name: "double 05", Val: " -15.23  ", Want: -15.23},

		{Name: "double 20", Val: "N 15.23°", Want: 15.23},
		{Name: "double 20", Val: "15.23°N", Want: 15.23},
		{Name: "double 20", Val: "15.23° N", Want: 15.23},
		{Name: "double 20", Val: "S 15.23°", Want: -15.23},
		{Name: "double 20", Val: "15.23°S", Want: -15.23},
		{Name: "double 20", Val: "15.23° S", Want: -15.23},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LatitudeFromString(unCas.Val)
			if !got.EqualsInDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestCreateLatitudeFromString_DecimalDegree(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double dec 1", Val: "N 15°23.23", Want: 15.387166666666},
		{Name: "double dec 1", Val: "N 15°23.23'", Want: 15.387166666666},
		{Name: "double dec 1", Val: "15°23.23N", Want: 15.387166666666},
		{Name: "double dec 1", Val: "15°23.23'N", Want: 15.387166666666},
		{Name: "double dec 11", Val: "S 15°23.23", Want: -15.3871666666663},
		{Name: "double dec 11", Val: "S 15°23.23'", Want: -15.387166666666},
		{Name: "double dec 11", Val: "15°23.23S", Want: -15.387166666666},
		{Name: "double dec 11", Val: "15°23.23'S", Want: -15.387166666666},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LatitudeFromString(unCas.Val)
			if !got.EqualsInDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestCreateLatitudeFromString_DecimalDegreMinute(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double dec dec 01", Val: `N 15°23'05.05`, Want: 15.3847361111111},
		{Name: "double dec dec 02", Val: `N 15°23'05.05"`, Want: 15.3847361111111},
		{Name: "double dec dec 01", Val: `15°23'05.05N`, Want: 15.3847361111111},
		{Name: "double dec dec 02", Val: `15°23'05.05"N`, Want: 15.3847361111111},

		{Name: "double dec dec 01", Val: `S 15°23'05.05`, Want: -15.3847361111111},
		{Name: "double dec dec 02", Val: `S 15°23'05.05"`, Want: -15.3847361111111},
		{Name: "double dec dec 01", Val: `15°23'05.05S`, Want: -15.3847361111111},
		{Name: "double dec dec 02", Val: `15°23'05.05"S`, Want: -15.3847361111111},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LatitudeFromString(unCas.Val)
			if !got.EqualsInDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestLatitudeRejectsOutOfRangeAndConflictingSign(t *testing.T) {
	for _, input := range []string{"90.01", "S -15"} {
		t.Run(input, func(t *testing.T) {
			if _, err := types.LatitudeFromString(input); err == nil {
				t.Errorf("LatitudeFromString(%q) devrait retourner une erreur", input)
			}
		})
	}
}

func TestLatitudeBoundariesAndDirection(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  float64
	}{
		{input: "0", want: 0},
		{input: "90N", want: 90},
		{input: "90S", want: -90},
		{input: "-12.5", want: -12.5},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := types.LatitudeFromString(tc.input)
			if err != nil {
				t.Fatalf("LatitudeFromString(%q) : %v", tc.input, err)
			}
			assertCoordinateNear(t, got.Deg(), tc.want)
		})
	}
}

func assertPanics(t *testing.T, name string, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Errorf("%s devrait paniquer", name)
		}
	}()
	f()
}

func TestLatitudeStringAndAccessors(t *testing.T) {
	north, err := types.LatitudeFromString("48.5N")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := north.String(), "48.50° (N 48.50° [N 48°30.00'] (N 48°30'0.00\"))"; got != want {
		t.Errorf("String() = %q, attendu %q", got, want)
	}
	assertCoordinateNear(t, north.Angle().Deg(), 48.5)
	assertCoordinateNear(t, north.Rad(), 48.5*private_types.DEG2RAD)

	south, err := types.LatitudeFromString("-12.5")
	if err != nil {
		t.Fatal(err)
	}
	if got, want := south.String(), "-12.50° (S 12.50° [S 12°30.00'] (S 12°30'0.00\"))"; got != want {
		t.Errorf("String() = %q, attendu %q", got, want)
	}
	assertCoordinateNear(t, south.Angle().Deg(), 12.5)
	assertCoordinateNear(t, south.Deg(), -12.5)
	assertCoordinateNear(t, south.Rad(), -12.5*private_types.DEG2RAD)
}

func TestSensConstantsString(t *testing.T) {
	if got := types.N.String(); got != "N" {
		t.Errorf("N.String() = %q, attendu \"N\"", got)
	}
	if got := types.S.String(); got != "S" {
		t.Errorf("S.String() = %q, attendu \"S\"", got)
	}
	if got := types.E.String(); got != "E" {
		t.Errorf("E.String() = %q, attendu \"E\"", got)
	}
	if got := types.W.String(); got != "W" {
		t.Errorf("W.String() = %q, attendu \"W\"", got)
	}
}

func TestLatitudeSetDeg(t *testing.T) {
	lat := types.NewLatitude()
	if lat.SetDeg(10) != lat {
		t.Error("SetDeg() devrait retourner la latitude (chaînage)")
	}
	assertCoordinateNear(t, lat.Deg(), 10)

	lat.SetSens(types.S)
	assertCoordinateNear(t, lat.Deg(), -10)
}

func TestLatitudeSetAngle(t *testing.T) {
	lat := types.NewLatitude()
	angle := private_types.NewAngle().SetDeg(20)
	if lat.SetAngle(angle) != lat {
		t.Error("SetAngle() devrait retourner la latitude (chaînage)")
	}
	assertCoordinateNear(t, lat.Deg(), 20)
}

func TestLatitudeFromStringErrors(t *testing.T) {
	for _, input := range []string{
		"1.2.3",  // angle illisible
		"91",     // > 90°
		"-91",    // > 90° en négatif
		"-15N",   // signe + sens
		"N15S",   // sens avant et après
		"S 15 N", // sens avant et après
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := types.LatitudeFromString(input); err == nil {
				t.Errorf("LatitudeFromString(%q) devrait retourner une erreur", input)
			}
		})
	}
}

func TestLatitudeMarshalJSON(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  string
	}{
		{input: "48.5N", want: "48.5"},
		{input: "12.5S", want: "-12.5"},
		{input: "0", want: "0"},
	} {
		t.Run(tc.input, func(t *testing.T) {
			lat, err := types.LatitudeFromString(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(lat)
			if err != nil {
				t.Fatalf("MarshalJSON() : %v", err)
			}
			if string(data) != tc.want {
				t.Errorf("JSON = %s, attendu %s", data, tc.want)
			}
		})
	}
}

func TestLatitudeMarshalJSONUninitialized(t *testing.T) {
	if _, err := json.Marshal(types.Latitude{}); err == nil {
		t.Error("MarshalJSON() d'une latitude non initialisée devrait retourner une erreur")
	}
}

func TestLatitudeUnmarshalJSON(t *testing.T) {
	var lat types.Latitude
	if err := json.Unmarshal([]byte("-12.5"), &lat); err != nil {
		t.Fatalf("UnmarshalJSON() : %v", err)
	}
	assertCoordinateNear(t, lat.Deg(), -12.5)
}

func TestLatitudeUnmarshalJSONErrors(t *testing.T) {
	for _, input := range []string{
		`"abc"`, // pas un nombre
		`91`,    // hors limites
		`-91`,   // hors limites
	} {
		t.Run(input, func(t *testing.T) {
			var lat types.Latitude
			if err := json.Unmarshal([]byte(input), &lat); err == nil {
				t.Errorf("UnmarshalJSON(%s) devrait retourner une erreur", input)
			}
		})
	}
}
