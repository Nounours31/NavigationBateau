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
	log "sfalogger/sfa/log"
)

var logger slog.Logger = log.LoggerFactoryGetLogger("Latitude", slog.LevelInfo)

// Contrat d'entrée : ce que VOTRE package exige pour fonctionner
type ILatitude interface {
	GetVal() (float64, error)
}

type sensLat struct { // unexported type users can't construct their own.
	private_types.Sens
}

func (this *sensLat) String() string {
	return this.Sens.String()
}

var (
	N sensLat = sensLat{
		Sens: private_types.Nord,
	}
	S sensLat = sensLat{
		Sens: private_types.Sud,
	}
)

type Latitude struct {
	_val *private_types.Angle
	sensLat
}

func (this *Latitude) Angle() *private_types.Angle {
	return this._val
}

func (this *Latitude) Deg() float64 {
	var retour float64 = 0.0
	retour = this.sensLat.Value() * this._val.Deg()
	return retour
}

func (this *Latitude) Sec() float64 {
	var retour float64 = 0.0
	retour = this.sensLat.Value() * this._val.Sec()
	return retour
}

func (this *Latitude) equalsInDeg(o float64) bool {
	var angle = private_types.NewAngleromAngle(this._val)
	angle = angle.SetDeg(angle.Deg() * this.Value())
	return angle.EqualsFromDeg(o)
}

func (this *Latitude) String() string {
	return fmt.Sprintf("%s %s", this.Sens.String(), this._val.String())
}

func NewLatitude(valAsSec float64, sens sensLat) *Latitude {
	var retour Latitude = Latitude{
		_val:    private_types.NewAngle(valAsSec),
		sensLat: sens,
	}
	return &retour
}

func LatitudeFromString(val string) (*Latitude, error) {
	logger.Info("Toto")
	var lat *Latitude = NewLatitude(0, N)
	var err error = nil

	regExpAngle, _ := regexp.Compile(`^\s*([NnSs])?\s*([\+\-0-9°'".,\s]+)\s*([NnSs])?\s*$`)
	if regExpAngle.MatchString(val) {
		matches := regExpAngle.FindAllStringSubmatch(val, -1)

		for _, match := range matches {
			var coef float64 = 1.0
			var hasSens bool = false
			// suppression des ' ' dans le chiffre
			value := strings.ReplaceAll(match[1], " ", "")
			if strings.ToLower(value) == "n" || strings.ToLower(value) == "s" {
				if strings.ToLower(value) == "s" {
					coef = -1.0
				}
				hasSens = true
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
			if (a.Deg() < 0.0) && (hasSens) {
				err = fmt.Errorf("On ne peut pas avoir sens et signe : %s", val)
				return lat, err
			} else if a.Deg() < 0.0 {
				coef = -1.0
				a.SetDeg(-1.0 * a.Deg())
				hasSens = true
			}

			value = strings.ReplaceAll(match[3], " ", "")
			if (hasSens) && (strings.ToLower(value) == "n" || strings.ToLower(value) == "s") {
				err = fmt.Errorf("On ne peut pas avoir sens et signe : %s", val)
				return lat, err
			}

			if strings.ToLower(value) == "s" {
				coef = -1.0
			}

			var sens sensLat = N
			if coef < 0 {
				sens = S
			}
			lat = NewLatitude(a.Sec(), sens)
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
