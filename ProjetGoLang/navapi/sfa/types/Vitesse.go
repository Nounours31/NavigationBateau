package types

import (
	"fmt"
	"navapi/internal/private_types"
	"time"
)

type Vitesse float64 // en interne je stocke des mètres par seconde

func NewVitesse() *Vitesse {
	var x = Vitesse(0)
	return &x
}

func (this *Vitesse) SetAsKnots(val float64) *Vitesse {
	return this.SetAsKmh(val * private_types.Noeud2kmh)
}

func (this *Vitesse) SetAsKmh(val float64) *Vitesse {
	*this = Vitesse(val)
	return this
}

func (this Vitesse) Knots() float64 {
	return this.Kmh() / private_types.Noeud2kmh
}

func (this Vitesse) Kmh() float64 {
	return float64(this)
}

// DistanceOver retourne la distance parcourue à cette vitesse pendant la durée donnée.
func (this Vitesse) DistanceOver(d time.Duration) Distance {
	return *NewDistance().SetAsKm(this.Kmh() * d.Hours())
}

func (this Vitesse) String() string {
	return fmt.Sprintf("%.2f kn [%.2f km/h]", this.Knots(), this.Kmh())
}
