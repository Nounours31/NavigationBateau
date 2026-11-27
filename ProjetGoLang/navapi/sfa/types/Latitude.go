package types

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"strconv"
	"strings"

	"navapi/internal/private_types"
	"sfalogger/sfa/logger"
)

var _log slog.Logger = logger.LoggerFactoryGetLogger("Latitude", slog.LevelInfo)

// Contrat d'entrée : ce que VOTRE package exige pour fonctionner
type ILatitude interface {
	GetVal() (float64, error)
}

type sensLat struct { // unexported type users can't construct their own.
	private_types.Sens
}

func (this sensLat) String() string {
	return this.Sens.String()
}

type Latitude struct {
	_val *private_types.Angle
	sensLat
}

func (this *Latitude) Angle() *private_types.Angle {
	return this._val
}

func (this *Latitude) SetAngle(x *private_types.Angle) *Latitude {
	if x.Deg() < 0 {
		this.SetSens(S)
	} else {
		this.SetSens(N)
	}
	this._val = x.SetDeg(math.Abs(x.Deg()))
	this.Normalise()
	return this
}

func (this *Latitude) Rad() float64 {
	var retour float64 = this.Deg() * private_types.DEG2RAD
	return retour
}

func (this *Latitude) Deg() float64 {
	var retour float64 = this.Angle().Deg() * this.Sens().Value()
	return retour
}

func (this *Latitude) SetDeg(x float64) *Latitude {
	if x < 0 {
		this.SetSens(S)
	} else {
		this.SetSens(N)
	}
	this.Angle().SetDeg(math.Abs(x))
	this.Normalise()
	return this
}

func (this *Latitude) Equals(o *Latitude) bool {
	if this.Sens() != o.Sens() {
		return false
	}
	return this.Angle().Equals(o.Angle())
}

func (this *Latitude) String() string {
	return fmt.Sprintf("%.2f° (%s)", this.Deg(), this.Angle().StringAvecSens(this.Sens().String()))
}

func NewLatitude() *Latitude {
	var retour Latitude = Latitude{
		_val:    private_types.NewAngle(),
		sensLat: N,
	}
	return &retour
}

func (this *Latitude) Normalise() *Latitude {
	this.Angle().SetDeg(math.Abs(this.Deg()))

	if this.Angle().Deg() > 180.0 {
		panic("Latitude > 180")
	}

	for this.Angle().Deg() > 90.0 {
		this.Angle().SetDeg(90 - (this.Angle().Deg() - 90.0))
	}
	if this.Angle().Deg() < 0.0 {
		panic("Latitude < 0")
	}
	return this
}

func (this *Latitude) SetSens(s sensLat) *Latitude {
	this.sensLat = s
	return this
}

func (this Latitude) Sens() sensLat {
	return this.sensLat
}

func LatitudeFromString(val string) (*Latitude, error) {
	_log.Info("Toto")
	var lat *Latitude = NewLatitude()
	var err error = fmt.Errorf("Latitude non valide")

	regExpAngle, _ := regexp.Compile(`^\s*([NnSs])?\s*([\+\-0-9°'".,\s]+)\s*([NnSs])?\s*$`)
	if regExpAngle.MatchString(val) {
		matches := regExpAngle.FindAllStringSubmatch(val, -1)

		for _, match := range matches {
			// suppression des ' ' dans le chiffre
			var sens1 *sensLat = nil
			value := strings.ReplaceAll(match[1], " ", "")
			if strings.ToLower(value) == "s" {
				sens1 = &S
			}
			if strings.ToLower(value) == "n" {
				sens1 = &N
			}

			// suppression des ' ' dans le chiffre
			value = strings.ReplaceAll(match[2], " ", "")
			a, errConv := private_types.AngleFromString(value)
			if errConv != nil {
				err = errConv
				return lat, err
			}
			if math.Abs(a.Deg()) > 90.0 {
				err = fmt.Errorf("Angle > 90° (%s)- KO ", val)
				return lat, err
			}
			if (a.Deg() < 0.0) && (sens1 != nil) {
				err = fmt.Errorf("On ne peut pas avoir sens et signe : %s", val)
				return lat, err
			}

			var sens2 *sensLat = nil
			value = strings.ReplaceAll(match[3], " ", "")
			if strings.ToLower(value) == "s" {
				sens2 = &S
			}
			if strings.ToLower(value) == "n" {
				sens2 = &N
			}
			if (a.Deg() < 0.0) && (sens2 != nil) {
				err = fmt.Errorf("On ne peut pas avoir sens et signe : %s", val)
				return lat, err
			}
			if sens1 != nil && sens2 != nil && *sens1 != *sens2 {
				err = fmt.Errorf("On ne peut pas avoir sens et signe : %s", val)
				return lat, err
			}

			var sens sensLat = N
			if sens1 != nil {
				sens = *sens1
			}
			if sens2 != nil {
				sens = *sens2
			}
			if a.Deg() < 0.0 {
				sens = S
				a.SetDeg(math.Abs(a.Deg()))
			}

			if sens == S {
				a.SetDeg(-1.0 * math.Abs(a.Deg()))
			}
			lat = NewLatitude()
			lat.SetAngle(a)
			err = nil
		}
	}
	return lat, err
}

func (c Latitude) MarshalJSON() ([]byte, error) {
	if c._val == nil || c.sensLat.Value() == 0 {
		return nil, fmt.Errorf("latitude non initialisée")
	}
	return json.Marshal(c.Deg())
}

func (c *Latitude) UnmarshalJSON(data []byte) error {
	var degrees float64
	if err := json.Unmarshal(data, &degrees); err != nil {
		return err
	}

	valid, err := LatitudeFromString(strconv.FormatFloat(degrees, 'f', -1, 64))
	if err != nil {
		return err
	}
	*c = *valid
	return nil
}
