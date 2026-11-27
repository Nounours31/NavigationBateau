package types

import (
	"fmt"
	"navapi/internal/private_types"
)

type Distance float64 // en interne je stock des metres

func NewDistance() *Distance {
	var x = Distance(0)
	return &x
}

func (this *Distance) SetAsM(val float64) *Distance {
	*this = Distance(val)
	return this
}

func (this *Distance) SetAsKm(val float64) *Distance {
	return this.SetAsM(val * private_types.KmEnMetre)
}

func (this *Distance) SetAsMn(val float64) *Distance {
	return this.SetAsM(val * private_types.MilleNautiqueEnMetre)
}

func (this Distance) m() float64 {
	return float64(this)
}

func (this Distance) Mn() float64 {
	return this.m() / private_types.MilleNautiqueEnMetre
}

func (this Distance) Km() float64 {
	return this.m() / private_types.KmEnMetre
}

func (this Distance) String() string {
	var s string = fmt.Sprintf("%.2f Mn [%.2f km]", this.Mn(), this.Km())
	return s
}
