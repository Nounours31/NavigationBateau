package private_types_test

import (
	"navapi/internal/private_types"
	"testing"
)

func TestCreateAngleFromString_Float(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double 1", Val: "15.23", Want: 15.23},
		{Name: "double 2", Val: " 15.23  ", Want: 15.23},
		{Name: "double 3", Val: "-15.23", Want: -15.23},
		{Name: "double 4", Val: " - 15.23  ", Want: -15.23},

		{Name: "double 10", Val: "15.", Want: 15.0},
		{Name: "double 11", Val: " 15.  ", Want: 15.0},
		{Name: "double 12", Val: " 15  ", Want: 15.0},
		{Name: "double 13", Val: "15", Want: 15.0},
		{Name: "double 14", Val: "-15.", Want: -15.0},
		{Name: "double 15", Val: " - 15.  ", Want: -15.0},
		{Name: "double 16", Val: "-15", Want: -15.0},
		{Name: "double 17", Val: " - 15  ", Want: -15.0},

		{Name: "double 20", Val: "15.23°", Want: 15.23},
		{Name: "double 21", Val: " 15.23  °", Want: 15.23},
		{Name: "double 22", Val: "-15.23°", Want: -15.23},
		{Name: "double 23", Val: " - 15.23 ° ", Want: -15.23},

		{Name: "double 30", Val: "15.°", Want: 15.0},
		{Name: "double 31", Val: " 15.  °", Want: 15.0},
		{Name: "double 32", Val: " 15  °", Want: 15.0},
		{Name: "double 33", Val: "15°", Want: 15.0},
		{Name: "double 34", Val: "-15.°", Want: -15.0},
		{Name: "double 35", Val: " - 15. ° ", Want: -15.0},
		{Name: "double 36", Val: "-15°", Want: -15.0},
		{Name: "double 37", Val: " - 15 ° ", Want: -15.0},

		{Name: "double 40", Val: "  400° ", Want: 400.0},
		{Name: "double 41", Val: "  -400° ", Want: -400.0},
		{Name: "double 42", Val: "-400°", Want: -400.0},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := private_types.AngleFromString(unCas.Val)
			if !got.EqualsFromDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestCreateAngleFromString_DecimalDegree(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double dec 1", Val: "15°23.23", Want: 15.387166666666},
		{Name: "double dec 2", Val: " 15°23.23 ", Want: 15.387166666666},
		{Name: "double dec 3", Val: " 15 ° 23.23 ", Want: 15.387166666666},

		{Name: "double dec 11", Val: "-15°23.23", Want: 344.61283333333 - 360},
		{Name: "double dec 12", Val: "- 15°23.23 ", Want: 344.61283333333 - 360},
		{Name: "double dec 13", Val: " - 15 ° 23.23 ", Want: 344.61283333333 - 360},

		{Name: "double dec 21", Val: "15°23.23'", Want: 15.387166666666},
		{Name: "double dec 22", Val: " 15°23.23 ' ", Want: 15.387166666666},
		{Name: "double dec 23", Val: " 15 ° 23.23 ' ", Want: 15.387166666666},

		{Name: "double dec 31", Val: "-15°23.23'", Want: 344.61283333333 - 360},
		{Name: "double dec 32", Val: "- 15°23.23 ' ", Want: 344.61283333333 - 360},
		{Name: "double dec 33", Val: " - 15 ° 23.23 ' ", Want: 344.61283333333 - 360},

		{Name: "double dec 41", Val: "15°23'", Want: 15.3833333333},
		{Name: "double dec 42", Val: " 15 ° 23 ' ", Want: 15.3833333333},
		{Name: "double dec 43", Val: "-15°23'", Want: 344.6166666666 - 360},
		{Name: "double dec 44", Val: "- 15°23 ' ", Want: 344.6166666666 - 360},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := private_types.AngleFromString(unCas.Val)
			if !got.EqualsFromDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestCreateAngleFromString_DecimalDegreMinute(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double dec dec 01", Val: `15°23'05.05`, Want: 15.3847361111111},
		{Name: "double dec dec 02", Val: `15°23'05.05"`, Want: 15.3847361111111},
		{Name: "double dec dec 03", Val: ` 15 °  23 ' 05.05 `, Want: 15.3847361111111},
		{Name: "double dec dec 04", Val: ` 15 ° 23 ' 05.05" `, Want: 15.3847361111111},
		{Name: "double dec dec 05", Val: ` 15°23' 05.05 " `, Want: 15.3847361111111},

		{Name: "double dec dec 11", Val: `-15°23'05.05`, Want: -15.3847361111111},
		{Name: "double dec dec 12", Val: `-15°23'05.05"`, Want: -15.3847361111111},
		{Name: "double dec dec 13", Val: ` - 15°23'05.05 `, Want: -15.3847361111111},
		{Name: "double dec dec 14", Val: `-  15°23'05.05" `, Want: -15.3847361111111},
		{Name: "double dec dec 15", Val: ` - 15°23'05.05 " `, Want: -15.3847361111111},

		{Name: "double dec dec 21", Val: `-15°23'05`, Want: -15.3847222222222},
		{Name: "double dec dec 22", Val: `-15°23'05"`, Want: -15.3847222222222},
		{Name: "double dec dec 23", Val: ` - 15°23'05 `, Want: -15.3847222222222},
		{Name: "double dec dec 24", Val: `-  15°23'05" `, Want: -15.3847222222222},
		{Name: "double dec dec 25", Val: ` - 15°23'05 " `, Want: -15.3847222222222},

		{Name: "double dec dec 31", Val: `15°23'05`, Want: 15.3847222222222},
		{Name: "double dec dec 32", Val: `15°23'05"`, Want: 15.3847222222222},
		{Name: "double dec dec 33", Val: `  15°23'05 `, Want: 15.3847222222222},
		{Name: "double dec dec 34", Val: `  15°23'05" `, Want: 15.3847222222222},
		{Name: "double dec dec 35", Val: `  15°23'05 " `, Want: 15.3847222222222},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := private_types.AngleFromString(unCas.Val)
			if !got.EqualsFromDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestAngleString(t *testing.T) {
	// Format : "<deg décimaux>° [<deg>°<min décimales>] (<deg>°<min>'<sec>")"
	for _, tc := range []struct {
		name string
		sec  float64
		want string
	}{
		{name: "zéro", sec: 0, want: `0.00° [0°0.00'] (0°0'0.00")`},
		{name: "degrés entiers", sec: 90 * 3600, want: `90.00° [90°0.00'] (90°0'0.00")`},
		{name: "demi-degré", sec: 0.5 * 3600, want: `0.50° [0°30.00'] (0°30'0.00")`},
		{name: "degrés et minutes", sec: 15.5 * 3600, want: `15.50° [15°30.00'] (15°30'0.00")`},
		{name: "degrés minutes secondes", sec: 15*3600 + 23*60 + 5.05, want: `15.38° [15°23.08'] (15°23'5.05")`},
		{name: "une seconde", sec: 1, want: `0.00° [0°0.02'] (0°0'1.00")`},
		{name: "arrondi des degrés", sec: 3599, want: `1.00° [0°59.98'] (0°59'59.00")`},
		{name: "plus d'un tour", sec: 400 * 3600, want: `400.00° [400°0.00'] (400°0'0.00")`},
		{name: "négatif degrés et minutes", sec: -15.5 * 3600, want: `-15.50° [-15°30.00'] (-15°30'0.00")`},
		{name: "négatif degrés minutes secondes", sec: -(15*3600 + 23*60 + 5.05), want: `-15.38° [-15°23.08'] (-15°23'5.05")`},
		{name: "négatif degrés entiers", sec: -90 * 3600, want: `-90.00° [-90°0.00'] (-90°0'0.00")`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			angle := private_types.NewAngle().SetSecondes(tc.sec)
			if got := angle.String(); got != tc.want {
				t.Errorf("String() = %s, attendu %s", got, tc.want)
			}
		})
	}
}

func TestAngleStringFromParsedValue(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  string
	}{
		{input: "15.5", want: `15.50° [15°30.00'] (15°30'0.00")`},
		{input: `15°23'05.05"`, want: `15.38° [15°23.08'] (15°23'5.05")`},
		{input: `-15°23'05.05"`, want: `-15.38° [-15°23.08'] (-15°23'5.05")`},
	} {
		t.Run(tc.input, func(t *testing.T) {
			angle, err := private_types.AngleFromString(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got := angle.String(); got != tc.want {
				t.Errorf("String() = %s, attendu %s", got, tc.want)
			}
		})
	}
}
