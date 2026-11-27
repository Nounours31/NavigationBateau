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

	"sfalogger/sfa/logger"
)

var _log slog.Logger = logger.LoggerFactoryGetLogger("Angle", slog.LevelInfo)

type Angle struct {
	_asSecondes float64
}

// AsDeg returns the angle in decimal degrees.
func (this *Angle) Deg() float64 {
	return this.Sec() / DEG2SEC
}

// AsRad returns the angle in radians.
func (this *Angle) Rad() float64 {
	return this.Deg() * DEG2RAD
}

// AsSec returns the angle in arcseconds.
func (this *Angle) Sec() float64 {
	return this._asSecondes
}

// Deg sets the angle from decimal degrees.
func (this *Angle) SetDeg(deg float64) *Angle {
	this.SetSecondes(deg * 3600.0)
	return this
}

// Deg sets the angle from decimal degrees.
func (this *Angle) SetSecondes(x float64) *Angle {
	this._asSecondes = x
	return this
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
	return this.EqualsFromDeg(o.Deg())
}

// EqualsInDeg reports whether the angle equals the given decimal-degree value.
func (this *Angle) EqualsFromDeg(o float64) bool {
	if math.Abs(this._asSecondes-o*DEG2SEC) < ANGLE_EPSILON {
		return true
	}
	return false
}

func (this *Angle) String() string {
	return this.StringAvecSens("")
}

func (this *Angle) StringAvecSens(sens string) string {
	if sens == "" {
		sens = ""
	} else {
		sens = sens + " "
	}
	sec := this.Sec()
	coef := 1
	if sec < 0.0 {
		coef = -1
	}
	sec = math.Abs(sec)
	fDeg := sec / DEG2SEC
	iDeg := int(fDeg)
	fMin := sec/MIN2SEC - float64(iDeg)*DEG2MIN
	iMin := int(fMin)
	fSec := sec - float64(iDeg)*DEG2SEC - float64(iMin)*MIN2SEC
	return fmt.Sprintf("%s%.2f° [%s%d°%.2f'] (%s%d°%d'%.2f\")", sens, float64(coef)*fDeg, sens, coef*iDeg, fMin, sens, coef*iDeg, iMin, fSec)
}

// NewAngle creates an angle from a value in arcseconds.
func NewAngle() *Angle {
	var a Angle = Angle{
		_asSecondes: 0,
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
		a = NewAngle()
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
			return NewAngle(), err
		}

		value = strings.ReplaceAll(match[3], " ", "")
		valasminute, errMin := strconv.ParseFloat(value, 64)
		if errMin != nil {
			err = errMin
			return NewAngle(), err
		}

		value = strings.ReplaceAll(match[4], " ", "")
		valasseconde, errsec := strconv.ParseFloat(value, 64)
		if errsec != nil {
			err = errsec
			return NewAngle(), err
		}

		if (i + 1) == len(matches) {
			retour := NewAngle()
			retour.SetSecondes(coef * (valasDeg*DEG2SEC + valasminute*MIN2SEC + valasseconde))
			return retour, nil
		}
	}
	return NewAngle(), fmt.Errorf("impossible de decoder l'angle")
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
			return NewAngle(), err
		}

		value = strings.ReplaceAll(match[3], " ", "")
		valasminute, errMin := strconv.ParseFloat(value, 64)
		if errMin != nil {
			err = errMin
			return NewAngle(), err
		}

		retour := NewAngle()
		retour.SetSecondes(coef * (valasDeg*DEG2SEC + valasminute*MIN2SEC))
		return retour, nil
	}

	return NewAngle(), fmt.Errorf("impossible de decoder l'angle")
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
			return NewAngle(), err
		}
		retour := NewAngle()
		retour.SetSecondes(valasDeg * DEG2SEC)
		return retour, nil
	}
	return NewAngle(), fmt.Errorf("impossible de decoder l'angle")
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
