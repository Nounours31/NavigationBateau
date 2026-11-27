package types

import (
	"encoding/json"
	"fmt"
	"math"
	"navapi/internal/private_types"
	"regexp"
	"strconv"
	"strings"
)

// Contrat d'entrée : ce que VOTRE package exige pour fonctionner
type ILongitude interface {
	GetVal() (float64, error)
}

type sensLongitude struct { // unexported type users can't construct their own.
	private_types.Sens
}

func (this sensLongitude) String() string {
	return this.Sens.String()
}

type Longitude struct {
	_val *private_types.Angle
	sensLongitude
}

func (this *Longitude) Rad() float64 {
	var retour float64 = this.Deg() * private_types.DEG2RAD
	return retour
}

func (this *Longitude) Deg() float64 {
	return this.Angle().Deg() * this.Sens().Value()
}

func (this *Longitude) SetDeg(x float64) *Longitude {
	if x < 0 {
		this.SetSens(W)
	} else {
		this.SetSens(E)
	}
	this.Angle().SetDeg(math.Abs(x))
	this.Normalise()
	return this
}

func (this *Longitude) Normalise() *Longitude {
	this.Angle().SetDeg(math.Abs(this.Angle().Deg()))

	if this.Angle().Deg() > 360.0 {
		panic("Longitude > 360")
	}

	for this.Angle().Deg() > 180.0 {
		this.Angle().SetDeg(180 - (this.Angle().Deg() - 180.0))
		this.InverseSens()
	}
	if this.Angle().Deg() < 0.0 {
		panic("Longitude < 0")
	}
	return this
}

func (this *Longitude) InverseSens() *Longitude {
	if this.Sens() == E {
		this.SetSens(W)
	} else {
		this.SetSens(E)
	}
	return this
}

func (this *Longitude) Sens() sensLongitude {
	return this.sensLongitude
}

func (this *Longitude) SetSens(x sensLongitude) *Longitude {
	this.sensLongitude = x
	return this
}

func (this *Longitude) Angle() *private_types.Angle {
	return this._val
}

func (this *Longitude) SetAngle(x *private_types.Angle) *Longitude {
	if x.Deg() < 0.0 {
		this.SetSens(W)
	} else {
		this.SetSens(E)
	}
	this._val = x.SetDeg(math.Abs(x.Deg()))
	return this
}

func (this *Longitude) Equals(o *Longitude) bool {
	if this.Sens() != o.Sens() {
		return false
	}
	return this.Angle().Equals(o.Angle())
}

func (this Longitude) String() string {
	return fmt.Sprintf("%.2f° (%s)", this.Deg(), this.Angle().StringAvecSens(this.Sens().String()))
}

func NewLongitude() *Longitude {
	var retour Longitude = Longitude{
		_val:          private_types.NewAngle(),
		sensLongitude: E,
	}
	return &retour
}

func LongitudeFromString(val string) (*Longitude, error) {
	var longitude *Longitude = NewLongitude()
	var err error = fmt.Errorf("Longitude non valide %s", val)

	regExpAngle, _ := regexp.Compile(`^\s*([EeWwOo])?\s*([\+\-0-9°'".,\s]+)\s*([EeWwOo])?\s*$`)
	if regExpAngle.MatchString(val) {
		matches := regExpAngle.FindAllStringSubmatch(val, -1)

		for _, match := range matches {
			// suppression des ' ' dans le chiffre
			value := strings.ReplaceAll(match[1], " ", "")

			// on a un sens
			var sens1 *sensLongitude = nil
			if strings.ToLower(value) == "w" || strings.ToLower(value) == "o" {
				sens1 = &W
			}
			if strings.ToLower(value) == "e" {
				sens1 = &E
			}

			// suppression des ' ' dans le chiffre
			value = strings.ReplaceAll(match[2], " ", "")

			// on convertit la valeur en angle
			a, errConv := private_types.AngleFromString(value)
			if errConv != nil {
				err = errConv
				return longitude, err
			}

			// check si l'angle est valide
			if math.Abs(a.Deg()) > 180.0 {
				err = fmt.Errorf("Angle > 90° (%s)- KO ", val)
				return longitude, err
			}

			// check si l'angle < 0 et un sens
			if (a.Deg() < 0.0) && (sens1 != nil) {
				err = fmt.Errorf("On ne peut pas avoir sens et signe : %s", val)
				return longitude, err
			}

			var sens2 *sensLongitude = nil
			value = strings.ReplaceAll(match[3], " ", "")
			if strings.ToLower(value) == "w" || strings.ToLower(value) == "o" {
				sens2 = &W
			}
			if strings.ToLower(value) == "e" {
				sens2 = &E
			}

			if (a.Deg() < 0.0) && (sens2 != nil) {
				err = fmt.Errorf("On ne peut pas avoir sens et signe : %s", val)
				return longitude, err
			}

			// check si les sens sont différents
			if sens1 != nil && sens2 != nil && *sens1 != *sens2 {
				err = fmt.Errorf("On ne peut pas avoir sens et signe : %s", val)
				return longitude, err
			}

			var sens sensLongitude = E
			if sens1 != nil {
				sens = *sens1
			}
			if sens2 != nil {
				sens = *sens2
			}
			if a.Deg() < 0.0 {
				sens = W
				a.SetDeg(math.Abs(a.Deg()))
			}

			if sens == W {
				a.SetDeg(-1.0 * math.Abs(a.Deg()))
			}

			longitude = NewLongitude()
			longitude.SetAngle(a)
			err = nil
		}
	}
	return longitude, err
}

func (c Longitude) MarshalJSON() ([]byte, error) {
	if c._val == nil || c.sensLongitude.Value() == 0 {
		return nil, fmt.Errorf("longitude non initialisée")
	}
	return json.Marshal(c.Deg())
}

func (c *Longitude) UnmarshalJSON(data []byte) error {
	var degrees float64
	if err := json.Unmarshal(data, &degrees); err != nil {
		return err
	}

	valid, err := LongitudeFromString(strconv.FormatFloat(degrees, 'f', -1, 64))
	if err != nil {
		return err
	}
	*c = *valid
	return nil
}
