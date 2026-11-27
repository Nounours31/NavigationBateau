package private_types_test

import (
	"encoding/json"
	"math"
	"navapi/internal/private_types"
	"testing"
)

func assertAngleDeg(t *testing.T, got *private_types.Angle, want float64) {
	t.Helper()
	if math.Abs(got.Deg()-want) > 1e-9 {
		t.Errorf("angle = %v°, attendu %v°", got.Deg(), want)
	}
}

func TestAngleRad(t *testing.T) {
	angle := private_types.NewAngle().SetDeg(180)
	if math.Abs(angle.Rad()-math.Pi) > 1e-12 {
		t.Errorf("Rad() = %v, attendu %v", angle.Rad(), math.Pi)
	}
}

func TestAngleNormalize(t *testing.T) {
	for _, tc := range []struct {
		name string
		deg  float64
		want float64
	}{
		{name: "déjà normalisé", deg: 90, want: 90},
		{name: "négatif", deg: -90, want: 270},
		{name: "supérieur à un tour", deg: 450, want: 90},
		{name: "plusieurs tours négatifs", deg: -810, want: 270},
	} {
		t.Run(tc.name, func(t *testing.T) {
			angle := private_types.NewAngle().SetDeg(tc.deg)
			if angle.Normalize() != angle {
				t.Error("Normalize() devrait retourner l'angle (chaînage)")
			}
			assertAngleDeg(t, angle, tc.want)
		})
	}
}

func TestAngleEquals(t *testing.T) {
	zero := private_types.NewAngle()
	if !zero.Equals(private_types.NewAngle()) {
		t.Error("deux angles nuls devraient être égaux")
	}
	if zero.Equals(private_types.NewAngle().SetDeg(20)) {
		t.Error("0° ne devrait pas être égal à 20°")
	}
}

func TestAngleEqualsNonZero(t *testing.T) {
	a := private_types.NewAngle().SetDeg(15.5)

	if !a.Equals(private_types.NewAngle().SetDeg(15.5)) {
		t.Error("deux angles identiques non nuls devraient être égaux")
	}
	if !a.Equals(a) {
		t.Error("un angle devrait être égal à lui-même")
	}
	if !private_types.NewAngle().SetDeg(-42.25).Equals(private_types.NewAngle().SetDeg(-42.25)) {
		t.Error("deux angles négatifs identiques devraient être égaux")
	}
	if a.Equals(private_types.NewAngle().SetDeg(15.6)) {
		t.Error("15.5° ne devrait pas être égal à 15.6°")
	}
	// Écart inférieur à ANGLE_EPSILON (1e-3 seconde d'arc) : considéré égal.
	if !a.Equals(private_types.NewAngle().SetSecondes(a.Sec() + private_types.ANGLE_EPSILON/2)) {
		t.Error("un écart inférieur à ANGLE_EPSILON devrait être toléré")
	}
}

func TestAngleEqualsFromDegDifferent(t *testing.T) {
	angle := private_types.NewAngle().SetDeg(10)
	if !angle.EqualsFromDeg(10) {
		t.Error("10° devrait être égal à 10°")
	}
	if angle.EqualsFromDeg(20) {
		t.Error("10° ne devrait pas être égal à 20°")
	}
}

func TestNewAngleromAngleCopiesValue(t *testing.T) {
	source := private_types.NewAngle().SetDeg(42)
	copied := private_types.NewAngleromAngle(source)

	assertAngleDeg(t, copied, 42)

	// La copie est indépendante de la source.
	copied.SetDeg(10)
	assertAngleDeg(t, source, 42)
}

func TestAngleFromStringErrors(t *testing.T) {
	for _, input := range []string{
		"",
		"abc",
		"1.2.3",       // format flottant, mais illisible
		".",           // format flottant, mais illisible
		"15°1.2.3",    // minutes décimales illisibles
		`15°23'1.2.3`, // secondes illisibles
	} {
		t.Run(input, func(t *testing.T) {
			if _, err := private_types.AngleFromString(input); err == nil {
				t.Errorf("AngleFromString(%q) devrait retourner une erreur", input)
			}
		})
	}
}

func TestAngleFromStringExplicitPlusSign(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  float64
	}{
		{input: "+15.5", want: 15.5},
		{input: "+15°30'", want: 15.5},
		{input: `+15°30'36"`, want: 15.51},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := private_types.AngleFromString(tc.input)
			if err != nil {
				t.Fatalf("AngleFromString(%q) : %v", tc.input, err)
			}
			assertAngleDeg(t, got, tc.want)
		})
	}
}

func TestAngleFromStringAcceptsCommaDecimalSeparator(t *testing.T) {
	got, err := private_types.AngleFromString("15,5")
	if err != nil {
		t.Fatal(err)
	}
	assertAngleDeg(t, got, 15.5)
}

func TestAngleJSONRoundTrip(t *testing.T) {
	angle := private_types.NewAngle().SetDeg(15.5)

	data, err := json.Marshal(angle)
	if err != nil {
		t.Fatalf("MarshalJSON() : %v", err)
	}
	if string(data) != "15.5" {
		t.Errorf("JSON = %s, attendu 15.5", data)
	}

	var decoded private_types.Angle
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("UnmarshalJSON() : %v", err)
	}
	assertAngleDeg(t, &decoded, 15.5)
}

func TestAngleUnmarshalJSONRejectsNonNumber(t *testing.T) {
	var angle private_types.Angle
	if err := json.Unmarshal([]byte(`"abc"`), &angle); err == nil {
		t.Error("UnmarshalJSON() d'une chaîne devrait retourner une erreur")
	}
}
