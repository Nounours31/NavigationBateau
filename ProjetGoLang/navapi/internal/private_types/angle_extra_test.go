package private_types_test

import (
	"navapi/internal/private_types"
	"testing"
)

func TestAngleStringAvecSens(t *testing.T) {
	for _, tc := range []struct {
		name string
		sens string
		sec  float64
		want string
	}{
		{name: "nord", sens: "N", sec: 15.5 * 3600, want: `N 15.50° [N 15°30.00'] (N 15°30'0.00")`},
		{name: "ouest", sens: "W", sec: 15*3600 + 23*60 + 5.05, want: `W 15.38° [W 15°23.08'] (W 15°23'5.05")`},
		{name: "une seconde", sens: "S", sec: 1, want: `S 0.00° [S 0°0.02'] (S 0°0'1.00")`},
		{name: "zéro", sens: "E", sec: 0, want: `E 0.00° [E 0°0.00'] (E 0°0'0.00")`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			angle := private_types.NewAngle().SetSecondes(tc.sec)
			if got := angle.StringAvecSens(tc.sens); got != tc.want {
				t.Errorf("StringAvecSens(%q) = %s, attendu %s", tc.sens, got, tc.want)
			}
		})
	}
}

func TestAngleStringAvecSensEmptyEqualsString(t *testing.T) {
	angle := private_types.NewAngle().SetDeg(15.5)
	if got, want := angle.StringAvecSens(""), angle.String(); got != want {
		t.Errorf("StringAvecSens(\"\") = %s, attendu %s", got, want)
	}
}
