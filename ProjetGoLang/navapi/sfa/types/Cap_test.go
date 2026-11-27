package types_test

import (
	"math"
	"testing"

	"navapi/internal/private_types"
	"navapi/sfa/types"
)

func assertCapNear(t *testing.T, got, want float64) {
	t.Helper()
	if math.IsNaN(got) || math.IsInf(got, 0) || math.Abs(got-want) > tolerance {
		t.Errorf("valeur = %v, attendu %v", got, want)
	}
}

func TestNewCap(t *testing.T) {
	for _, degrees := range []float64{0, 45, -90} {
		cap := types.NewCap().SetDeg(degrees)
		if cap == nil {
			t.Fatal("NewCap() a retourné nil")
		}
		assertCapNear(t, cap.Deg(), degrees)
	}
}

func TestCapFromAngle(t *testing.T) {
	angle := private_types.NewAngle()
	angle.SetDeg(45)

	cap := types.CapFromAngle(angle)
	if cap == nil {
		t.Fatal("CapFromAngle() a retourné nil")
	}
	assertCapNear(t, cap.Deg(), 45)
}

func TestCapDegRadAndSetters(t *testing.T) {
	cap := types.NewCap().SetDeg(180)
	assertCapNear(t, cap.Deg(), 180)
	assertCapNear(t, cap.Rad(), math.Pi)

	if got := cap.SetDeg(90); got != cap {
		t.Fatal("SetDeg doit retourner le pointeur sur le cap")
	}
	assertCapNear(t, cap.Deg(), 90)

	if got := cap.SetRad(math.Pi / 4); got != cap {
		t.Fatal("SetRad doit retourner le pointeur sur le cap")
	}
	assertCapNear(t, cap.Deg(), 45)
	assertCapNear(t, cap.Rad(), math.Pi/4)

	angle := private_types.NewAngle()
	angle.SetDeg(30)
	if got := cap.SetAngle(angle); got != cap {
		t.Fatal("SetAngle doit retourner le pointeur sur le cap")
	}
	assertCapNear(t, cap.Deg(), 30)
}

func TestCap2AngleMathematiques(t *testing.T) {
	for _, tc := range []struct {
		cap  float64
		want float64
	}{
		{cap: 0, want: 90},
		{cap: 90, want: 0},
		{cap: 180, want: -90},
	} {
		angle := types.NewCap().SetDeg(tc.cap).Cap2AngleMathematiques()
		assertCapNear(t, angle.Deg(), tc.want)
	}
}

func TestAngleMathematiques2Cap(t *testing.T) {
	for _, tc := range []struct {
		angle float64
		want  float64
	}{
		{angle: 90, want: 0},
		{angle: 0, want: 90},
		{angle: -90, want: 180},
	} {
		angle := *private_types.NewAngle()
		angle.SetDeg(tc.angle)
		cap := types.AngleMathematiques2Cap(angle)
		assertCapNear(t, cap.Deg(), tc.want)
	}
}
