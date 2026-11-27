package types

import (
	"navapi/internal/private_types"
)

type Cap float64

func NewCap() *Cap {
	cap := Cap(0.0)
	return &cap
}

func CapFromAngle(angle *private_types.Angle) *Cap {
	c := NewCap()
	c.SetDeg(angle.Deg())
	return c
}

func (this Cap) Deg() float64 {
	return float64(this)
}

func (this Cap) Rad() float64 {
	return this.Deg() * private_types.DEG2RAD
}

func (this *Cap) SetDeg(degrees float64) *Cap {
	*this = Cap(degrees)
	return this
}

func (this *Cap) SetRad(x float64) *Cap {
	this.SetDeg(x / private_types.DEG2RAD)
	return this
}

func (this *Cap) SetAngle(angle *private_types.Angle) *Cap {
	*this = Cap(angle.Deg())
	return this
}

func (this *Cap) Cap2AngleMathematiques() *private_types.Angle {
	// cap = 0 => angle = +90
	// cap = 180 => angle = -90
	var angleDeg float64 = 90 - this.Deg()
	x := private_types.NewAngle()
	x.SetDeg(angleDeg)
	return x
}

func AngleMathematiques2Cap(x private_types.Angle) *Cap {
	// cap = 0 => angle = +90
	// cap = 180 => angle = -90
	var angleDeg float64 = 90 - x.Deg()
	return NewCap().SetDeg(angleDeg)
}
