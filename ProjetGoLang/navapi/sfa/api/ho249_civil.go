package api

import (
	"fmt"
	"math"
	"time"
)

const (
	civilTwilightAltitude = -6.0
	civilTwilightSearch   = 24 * time.Hour
	civilTwilightStep     = 10 * time.Minute
)

// EtoileHO249Crepuscule contient les étoiles sélectionnées au crépuscule civil.
type EtoileHO249Crepuscule struct {
	UTC     time.Time
	Etoiles []EtoileHO249
}

// EtoilesHO249Crepuscules contient les suggestions du matin et du soir.
type EtoilesHO249Crepuscules struct {
	Matin *EtoileHO249Crepuscule
	Soir  *EtoileHO249Crepuscule
}

// EtoilesHO249AuxCrepuscules calcule les étoiles HO 249 aux crépuscules civils
// du matin et du soir les plus proches de l'instant UTC fourni.
// Un crépuscule est défini par le centre du Soleil à -6°; en l'absence de passage,
// le crépuscule correspondant est nil.
func EtoilesHO249AuxCrepuscules(lat, lon float64, utc time.Time) (EtoilesHO249Crepuscules, error) {
	if err := validateHO249Position(lat, lon); err != nil {
		return EtoilesHO249Crepuscules{}, err
	}

	sun, ok := CorpsParID("soleil")
	if !ok {
		return EtoilesHO249Crepuscules{}, fmt.Errorf("Soleil absent du catalogue astronomique")
	}
	matin, soir, err := heuresCrepusculeCivil(sun, lat, lon, utc)
	if err != nil {
		return EtoilesHO249Crepuscules{}, err
	}

	result := EtoilesHO249Crepuscules{}
	if matin != nil {
		etoiles, err := EtoilesHO249(lat, lon, *matin)
		if err != nil {
			return EtoilesHO249Crepuscules{}, err
		}
		result.Matin = &EtoileHO249Crepuscule{UTC: *matin, Etoiles: etoiles}
	}
	if soir != nil {
		etoiles, err := EtoilesHO249(lat, lon, *soir)
		if err != nil {
			return EtoilesHO249Crepuscules{}, err
		}
		result.Soir = &EtoileHO249Crepuscule{UTC: *soir, Etoiles: etoiles}
	}
	return result, nil
}

func heuresCrepusculeCivil(sun Corps, lat, lon float64, around time.Time) (matin, soir *time.Time, err error) {
	altitudeAt := func(at time.Time) (float64, error) {
		eph, ephErr := Ephemerides(sun, at)
		if ephErr != nil {
			return 0, ephErr
		}
		_, altitude, _ := HauteurAzimut(lat, lon, eph)
		return altitude, nil
	}

	start := around.Add(-civilTwilightSearch)
	end := around.Add(civilTwilightSearch)
	previousTime := start
	previousAltitude, err := altitudeAt(previousTime)
	if err != nil {
		return nil, nil, err
	}

	for at := start.Add(civilTwilightStep); !at.After(end); at = at.Add(civilTwilightStep) {
		altitude, altitudeErr := altitudeAt(at)
		if altitudeErr != nil {
			return nil, nil, altitudeErr
		}
		rising := previousAltitude < civilTwilightAltitude && altitude >= civilTwilightAltitude
		setting := previousAltitude > civilTwilightAltitude && altitude <= civilTwilightAltitude
		if rising || setting {
			crossing, crossingErr := refineCivilTwilight(altitudeAt, previousTime, at, rising)
			if crossingErr != nil {
				return nil, nil, crossingErr
			}
			if rising && (matin == nil || absDuration(crossing.Sub(around)) < absDuration(matin.Sub(around))) {
				value := crossing
				matin = &value
			}
			if setting && (soir == nil || absDuration(crossing.Sub(around)) < absDuration(soir.Sub(around))) {
				value := crossing
				soir = &value
			}
		}
		previousTime, previousAltitude = at, altitude
	}
	return matin, soir, nil
}

func refineCivilTwilight(altitudeAt func(time.Time) (float64, error), lo, hi time.Time, rising bool) (time.Time, error) {
	for range 32 {
		mid := lo.Add(hi.Sub(lo) / 2)
		altitude, err := altitudeAt(mid)
		if err != nil {
			return time.Time{}, err
		}
		if (altitude < civilTwilightAltitude) == rising {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo.Add(hi.Sub(lo) / 2), nil
}

func absDuration(d time.Duration) time.Duration {
	return time.Duration(math.Abs(float64(d)))
}
