package private_types

// ------------------------------------------
// Package private_types fournit des opérations sur les angles.
// ------------------------------------------
import (
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"strconv"
	"strings"

	log "sfalogger/sfa/log"
)

var _log slog.Logger = log.LoggerFactoryGetLogger("Angle", slog.LevelInfo)

const (
	DEG2SEC       = 3600.0
	MIN2SEC       = 60.0
	DEG2RAD       = math.Pi / 180.0
	ANGLE_EPSILON = 1e-3
)

type Angle struct {
	_asSecondes float64
}

// AsDeg returns the angle in decimal degrees.
func (this *Angle) Deg() float64 {
	return this._asSecondes / DEG2SEC
}

// AsSec returns the angle in arcseconds.
func (this *Angle) Sec() float64 {
	return this._asSecondes
}

// Deg sets the angle from decimal degrees.
func (this *Angle) SetDeg(deg float64) *Angle {
	this._asSecondes = deg * 3600.0
	return this
}

// AsRad returns the angle in radians.
func (this *Angle) Rad() float64 {
	return this.Deg() * DEG2RAD
}

// Normalize adjusts the angle to the range [0, 360] degrees.
func (this *Angle) Normalize() *Angle {

	for this._asSecondes < 0 {
		this._asSecondes += (360.0 * DEG2SEC)
	}
	for this._asSecondes > (360.0 * DEG2SEC) {
		this._asSecondes -= (360.0 * DEG2SEC)
	}
	return this
}

// Equals reports whether two angles differ by less than ANGLE_EPSILON arcseconds.
func (this *Angle) Equals(o *Angle) bool {
	return this.EqualsFromDeg(o._asSecondes * 3600.0)
}

// EqualsInDeg reports whether the angle equals the given decimal-degree value.
func (this *Angle) EqualsFromDeg(o float64) bool {
	if math.Abs(this._asSecondes-o*DEG2SEC) < ANGLE_EPSILON {
		return true
	}
	return false
}

func (this *Angle) String() string {
	return fmt.Sprintf("%f °", this.Deg())
}

// NewAngle creates an angle from a value in arcseconds.
func NewAngle(valAsSec float64) *Angle {
	var a Angle = Angle{
		_asSecondes: valAsSec,
	}
	return &a
}

// NewAngle creates an angle from a value in arcseconds.
func NewAngleromAngle(val *Angle) *Angle {
	var a Angle = Angle{
		_asSecondes: val._asSecondes,
	}
	return &a
}

// AngleFromString parses an angle expressed in decimal degrees, degrees and
// decimal minutes, or degrees, minutes, and seconds.
func AngleFromString(val string) (*Angle, error) {
	_log.Info(fmt.Sprintf("try to parse >%s< as angle", val))

	var a *Angle
	var err error
	// -------------------------------------------------------------------------------
	// cas 1
	//                            +/-     1.23        e        -        10.23       °
	// -------------------------------------------------------------------------------
	regExpFloat, _ := regexp.Compile(`^\s*([+-]?\s*[0-9.,]+)\s*°?\s*$`)
	regExpDegDecimal, _ := regexp.Compile(`^\s*([+-])?\s*([0-9]{1,4})\s*°\s*([0-9]{1,2}[.,0-9]*)\s*'?\s*$`)
	regExpDegMinDecimal, _ := regexp.Compile(`^\s*([+-])?\s*([0-9]{1,4})\s*°\s*([0-9]{1,2})\s*'\s*([0-9]{1,2}[.,0-9]*)\s*"?\s*$`)

	val = strings.ReplaceAll(val, ",", ".")

	if regExpFloat.MatchString(val) {
		matches := regExpFloat.FindAllStringSubmatch(val, -1)
		a, err = angleFromString_anglefloatant(matches)
	} else if regExpDegDecimal.MatchString(val) {
		matches := regExpDegDecimal.FindAllStringSubmatch(val, -1)
		a, err = angleFromString_angledecimal(matches)
	} else if regExpDegMinDecimal.MatchString(val) {
		matches := regExpDegMinDecimal.FindAllStringSubmatch(val, -1)
		a, err = angleFromString_angledecimaldegmin(matches)
	} else {
		a = NewAngle(0)
		err = fmt.Errorf("Impossible de decder %s", val)
	}

	return a, err
}

func angleFromString_angledecimaldegmin(matches [][]string) (*Angle, error) {
	var err error = nil

	for i, match := range matches {
		coef := 1.0
		// suppression des ' ' dans le chiffre
		value := strings.ReplaceAll(match[1], " ", "")
		if value == "-" {
			coef = -1.0
		}

		value = strings.ReplaceAll(match[2], " ", "")
		valasDeg, errConv := strconv.ParseFloat(value, 64)
		if errConv != nil {
			err = errConv
			return NewAngle(0), err
		}

		value = strings.ReplaceAll(match[3], " ", "")
		valasminute, errMin := strconv.ParseFloat(value, 64)
		if errMin != nil {
			err = errMin
			return NewAngle(0), err
		}

		value = strings.ReplaceAll(match[4], " ", "")
		valasseconde, errsec := strconv.ParseFloat(value, 64)
		if errsec != nil {
			err = errsec
			return NewAngle(0), err
		}

		if (i + 1) == len(matches) {
			return NewAngle(coef * (valasDeg*DEG2SEC + valasminute*MIN2SEC + valasseconde)), nil
		}
	}
	return NewAngle(0), fmt.Errorf("impossible de decoder l'angle")
}

func angleFromString_angledecimal(matches [][]string) (*Angle, error) {
	var err error = nil

	for _, match := range matches {
		coef := 1.0
		// suppression des ' ' dans le chiffre
		value := strings.ReplaceAll(match[1], " ", "")
		if value == "-" {
			coef = -1.0
		}

		value = strings.ReplaceAll(match[2], " ", "")
		valasDeg, errConv := strconv.ParseFloat(value, 64)
		if errConv != nil {
			err = errConv
			return NewAngle(0), err
		}

		value = strings.ReplaceAll(match[3], " ", "")
		valasminute, errMin := strconv.ParseFloat(value, 64)
		if errMin != nil {
			err = errMin
			return NewAngle(0), err
		}

		return NewAngle(coef * (valasDeg*DEG2SEC + valasminute*MIN2SEC)), nil
	}

	return NewAngle(0), fmt.Errorf("impossible de decoder l'angle")
}

func angleFromString_anglefloatant(matches [][]string) (*Angle, error) {
	var err error = nil

	// -------------------------------------------------------------------------------
	// cas 1
	//                            +/-     1.23                 °
	// -------------------------------------------------------------------------------
	for _, match := range matches {
		// suppression des ' ' dans le chiffre
		value := strings.ReplaceAll(match[1], " ", "")
		valasDeg, errConv := strconv.ParseFloat(value, 64)

		if errConv != nil {
			err = errConv
			return NewAngle(0), err
		}
		return NewAngle(valasDeg * DEG2SEC), nil
	}
	return NewAngle(0), fmt.Errorf("impossible de decoder l'angle")
}

func (a Angle) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.Deg())
}

func (a *Angle) UnmarshalJSON(data []byte) error {
	var degrees float64
	if err := json.Unmarshal(data, &degrees); err != nil {
		return err
	}
	a.SetDeg(degrees)
	return nil
}
