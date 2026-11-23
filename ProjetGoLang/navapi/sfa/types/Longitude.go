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

func (this *sensLongitude) String() string {
	return this.Sens.String()
}

var (
	W sensLongitude = sensLongitude{
		Sens: private_types.West,
	}
	E sensLongitude = sensLongitude{
		Sens: private_types.Est,
	}
)

type Longitude struct {
	_val *private_types.Angle
	sensLongitude
}

func (this *Longitude) Deg() float64 {
	var retour float64 = 0.0
	retour = this.sensLongitude.Value() * this._val.Deg()
	return retour
}

func (this *Longitude) Sec() float64 {
	var retour float64 = 0.0
	retour = this.sensLongitude.Value() * this._val.Sec()
	return retour
}

func (this *Longitude) Angle() *private_types.Angle {
	return this._val
}

func (this *Longitude) equalsFromDeg(o float64) bool {
	var a = private_types.NewAngle(this.Sec())
	return a.EqualsFromDeg(o)
}

func (this Longitude) String() string {
	return fmt.Sprintf("%s %s", this.sensLongitude.String(), this.Angle().String())
}

func NewLongitude(valAsDeg float64, sens sensLongitude) *Longitude {
	var retour Longitude = Longitude{
		_val:          private_types.NewAngle(valAsDeg * 3600.0),
		sensLongitude: sens,
	}
	return &retour
}

func LongitudeFromString(val string) (*Longitude, error) {
	var longitude *Longitude = NewLongitude(0, E)
	var err error = nil

	regExpAngle, _ := regexp.Compile(`^\s*([EeWwOo])?\s*([\+\-0-9°'".,\s]+)\s*([EeWwOo])?\s*$`)
	if regExpAngle.MatchString(val) {
		matches := regExpAngle.FindAllStringSubmatch(val, -1)

		for _, match := range matches {
			var coef float64 = 1.0
			var hasSens bool = false
			// suppression des ' ' dans le chiffre
			value := strings.ReplaceAll(match[1], " ", "")
			if strings.ToLower(value) == "e" || strings.ToLower(value) == "o" || strings.ToLower(value) == "w" {
				if strings.ToLower(value) == "w" || strings.ToLower(value) == "o" {
					coef = -1.0
				}
				hasSens = true
			}

			// suppression des ' ' dans le chiffre
			value = strings.ReplaceAll(match[2], " ", "")
			a, errConv := private_types.AngleFromString(value)
			if errConv != nil {
				err = errConv
				return longitude, err
			}
			if math.Abs(a.Deg()) > 180.0 {
				err = fmt.Errorf("Angle > 90° (%s)- KO ", val)
				return longitude, err
			}
			if (a.Deg() < 0.0) && (hasSens) {
				err = fmt.Errorf("On ne peut pas avoir sens et signe : %s", val)
				return longitude, err
			} else if a.Deg() < 0.0 {
				coef = -1.0
				a.SetDeg(-1.0 * a.Deg())
				hasSens = true
			}

			value = strings.ReplaceAll(match[3], " ", "")
			if (hasSens) && (strings.ToLower(value) == "e" || strings.ToLower(value) == "w" || strings.ToLower(value) == "o") {
				err = fmt.Errorf("On ne peut pas avoir sens et signe : %s", val)
				return longitude, err
			}

			if strings.ToLower(value) == "w" || strings.ToLower(value) == "o" {
				coef = -1.0
			}

			var sens sensLongitude = E
			if coef < 0 {
				sens = W
			}
			longitude = NewLongitude(a.Sec(), sens)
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
