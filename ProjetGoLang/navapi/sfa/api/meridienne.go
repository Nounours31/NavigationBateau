package api

import (
	"fmt"
	"math"
	"time"
)

const (
	meridienneWindow     = 3 * time.Hour
	meridienneStep       = 5 * time.Minute
	meridienneEarthNM    = 3440.065
	meridienneSearchSpan = 18 * time.Hour
)

// MeridienneRequest contains the observer, vessel motion, and sight conditions.
type MeridienneRequest struct {
	Body        string   `json:"body"`
	UTC         string   `json:"utc"`
	Lat         float64  `json:"lat"`
	Lon         float64  `json:"lon"`
	Course      float64  `json:"course"`
	Speed       float64  `json:"speed"`
	EyeHeight   float64  `json:"eyeHeight"`
	IndexError  float64  `json:"indexError"`
	Collimation float64  `json:"collimation"`
	Extra       float64  `json:"extra"`
	Temperature float64  `json:"temperature"`
	Pressure    float64  `json:"pressure"`
	Precision   float64  `json:"precision"`
	Limb        string   `json:"limb"`
	HsObserved  *float64 `json:"hsObserved,omitempty"`
}

type meridienneSample struct {
	UTC                string   `json:"utc"`
	MinutesFromTransit float64  `json:"minutesFromTransit"`
	Lat                float64  `json:"lat"`
	Lon                float64  `json:"lon"`
	Hc                 float64  `json:"hc"`
	Hs                 *float64 `json:"hs,omitempty"`
	Zn                 float64  `json:"zn"`
}

type meridiennePassage struct {
	DropDegrees float64 `json:"dropDegrees"`
	TargetHs    float64 `json:"targetHs"`
	BeforeUTC   string  `json:"beforeUtc"`
	AfterUTC    string  `json:"afterUtc"`
	MeanUTC     string  `json:"meanUtc"`
}

// MeridienneResponse contains the predicted transit and surrounding observations.
type MeridienneResponse struct {
	Body        string              `json:"body"`
	WindowMins  int                 `json:"windowMinutes"`
	TransitUTC  string              `json:"transitUtc"`
	Lat         float64             `json:"lat"`
	Lon         float64             `json:"lon"`
	Hc          float64             `json:"hc"`
	Hs          *float64            `json:"hs,omitempty"`
	Zn          float64             `json:"zn"`
	Dec         float64             `json:"dec"`
	GHA         float64             `json:"gha"`
	HsObserved  *float64            `json:"hsObserved,omitempty"`
	ObservedHo  *float64            `json:"observedHo,omitempty"`
	ObservedLat *float64            `json:"observedLat,omitempty"`
	Samples     []meridienneSample  `json:"samples"`
	Passages    []meridiennePassage `json:"passages"`
}

// CalculateMeridienne predicts a meridian transit and nearby equal-altitude passages.
func CalculateMeridienne(req MeridienneRequest, utc time.Time) (MeridienneResponse, error) {
	if !finiteMeridienne(req.Lat, req.Lon, req.Course, req.Speed, req.EyeHeight, req.IndexError,
		req.Collimation, req.Extra, req.Temperature, req.Pressure, req.Precision) {
		return MeridienneResponse{}, fmt.Errorf("valeurs non numériques")
	}
	if math.Abs(req.Lat) > 90 || math.Abs(req.Lon) > 180 {
		return MeridienneResponse{}, fmt.Errorf("position estimée hors limites")
	}
	if req.Course < 0 || req.Course >= 360 || req.Speed < 0 || req.Speed > 100 {
		return MeridienneResponse{}, fmt.Errorf("cap vrai attendu entre 0° et 360° (360 exclu), vitesse entre 0 et 100 nd")
	}
	latitudeSpan := req.Speed * meridienneSearchSpan.Hours() / 60 * math.Abs(math.Cos(req.Course*math.Pi/180))
	if math.Abs(req.Lat)+latitudeSpan >= 89.999 {
		return MeridienneResponse{}, fmt.Errorf("la route extrapolée atteindrait un pôle ; réduisez la durée de prévision ou modifiez le cap")
	}
	if req.EyeHeight < 0 || req.EyeHeight > 100 {
		return MeridienneResponse{}, fmt.Errorf("hauteur de l'œil attendue entre 0 et 100 m")
	}
	if req.Temperature < -50 || req.Temperature > 60 || req.Pressure < 850 || req.Pressure > 1100 {
		return MeridienneResponse{}, fmt.Errorf("conditions atmosphériques hors limites")
	}
	if req.Precision <= 0 || req.Precision > 30 {
		return MeridienneResponse{}, fmt.Errorf("précision de lecture attendue entre 0 et 30 minutes d'arc")
	}
	if req.Body == "" {
		req.Body = "soleil"
	}
	if req.Body != "soleil" && req.Body != "polaris" {
		return MeridienneResponse{}, fmt.Errorf("l'astre au méridien doit être le Soleil ou l'étoile Polaire")
	}
	if req.Limb != string(LimbeInferieur) && req.Limb != string(LimbeSuperieur) && req.Limb != string(LimbeCentre) {
		return MeridienneResponse{}, fmt.Errorf("limbe solaire invalide")
	}
	if req.Body == "polaris" {
		req.Limb = string(LimbeCentre)
	}
	if req.HsObserved != nil && (!finiteMeridienne(*req.HsObserved) || *req.HsObserved < 0 || *req.HsObserved > 90) {
		return MeridienneResponse{}, fmt.Errorf("Hs observée attendue entre 0° et 90°")
	}

	return calculateMeridienne(req, utc)
}

func calculateMeridienne(req MeridienneRequest, utc time.Time) (MeridienneResponse, error) {
	if req.Body == "" {
		req.Body = "soleil"
	}
	body, ok := CorpsParID(req.Body)
	if !ok {
		return MeridienneResponse{}, fmt.Errorf("astre absent du catalogue astronomique : %s", req.Body)
	}
	transit, err := findMeridianTransit(body, req, utc)
	if err != nil {
		return MeridienneResponse{}, err
	}
	transitPosition := meridiennePositionAt(req, utc, transit)
	transitEph, err := Ephemerides(body, transit)
	if err != nil {
		return MeridienneResponse{}, err
	}
	_, transitHc, transitZn := HauteurAzimut(transitPosition.lat, transitPosition.lon, transitEph)
	transitHs := meridienneHsForAltitude(transitEph, transitHc, req)
	window := meridienneWindow
	drops := []float64{0.25, 0.5, 1, 2}
	if body.ID == "polaris" {
		window = 6 * time.Hour
		drops = []float64{0.05, 0.1, 0.2, 0.4}
	}

	out := MeridienneResponse{
		Body:       body.ID,
		WindowMins: int(window.Minutes()),
		TransitUTC: transit.Format(time.RFC3339Nano),
		Lat:        transitPosition.lat,
		Lon:        transitPosition.lon,
		Hc:         transitHc,
		Hs:         transitHs,
		Zn:         transitZn,
		Dec:        transitEph.Dec,
		GHA:        transitEph.GHA,
		HsObserved: req.HsObserved,
	}
	if req.HsObserved != nil {
		reduced, reduceErr := ReductionVisee(Visee{
			Corps: body, UTC: transit, Hs: *req.HsObserved,
			ErreurIndex: req.IndexError, Collimation: req.Collimation, CorrectionDiverse: req.Extra,
			HauteurOeil: req.EyeHeight, Temperature: req.Temperature, Pression: req.Pressure,
			Limbe: Limbe(req.Limb), AvecPosition: true, Lat: transitPosition.lat, Lon: transitPosition.lon,
		})
		if reduceErr != nil {
			return MeridienneResponse{}, fmt.Errorf("réduction de la Hs méridienne : %w", reduceErr)
		}
		out.ObservedHo = &reduced.Ho
		out.ObservedLat = latitudeFromMeridianAltitude(reduced.Ho, transitEph.Dec, transitPosition.lat)
	}
	for offset := -window; offset <= window; offset += meridienneStep {
		at := transit.Add(offset)
		pos := meridiennePositionAt(req, utc, at)
		eph, ephErr := Ephemerides(body, at)
		if ephErr != nil {
			return MeridienneResponse{}, ephErr
		}
		_, hc, zn := HauteurAzimut(pos.lat, pos.lon, eph)
		out.Samples = append(out.Samples, meridienneSample{
			UTC: at.Format(time.RFC3339Nano), MinutesFromTransit: offset.Minutes(),
			Lat: pos.lat, Lon: pos.lon, Hc: hc, Hs: meridienneHsForAltitude(eph, hc, req), Zn: zn,
		})
	}
	out.Passages = meridienneEqualAltitudePassages(out.Samples, transit, transitHs, drops)
	return out, nil
}

func finiteMeridienne(values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

type meridiennePosition struct {
	lat float64
	lon float64
}

func meridiennePositionAt(req MeridienneRequest, reference, at time.Time) meridiennePosition {
	elapsedHours := at.Sub(reference).Hours()
	distance := req.Speed * math.Abs(elapsedHours) / meridienneEarthNM
	bearing := req.Course
	if elapsedHours < 0 {
		bearing += 180
	}
	bearingRad := bearing * math.Pi / 180
	lat1 := req.Lat * math.Pi / 180
	lon1 := req.Lon * math.Pi / 180
	deltaLat := distance * math.Cos(bearingRad)
	lat2 := lat1 + deltaLat
	deltaPsi := math.Log(math.Tan(math.Pi/4+lat2/2) / math.Tan(math.Pi/4+lat1/2))
	q := math.Cos(lat1)
	if math.Abs(deltaPsi) > 1e-12 {
		q = deltaLat / deltaPsi
	}
	lon2 := lon1 + distance*math.Sin(bearingRad)/q
	return meridiennePosition{lat: lat2 * 180 / math.Pi, lon: math.Remainder(lon2*180/math.Pi, 360)}
}

func signedLHA(e Ephemeride, lon float64) float64 {
	return math.Remainder(e.GHA+lon, 360)
}

func findMeridianTransit(body Corps, req MeridienneRequest, reference time.Time) (time.Time, error) {
	start := reference.Add(-meridienneSearchSpan)
	step := 30 * time.Minute
	prevTime := start
	prevPosition := meridiennePositionAt(req, reference, prevTime)
	prevEph, err := Ephemerides(body, prevTime)
	if err != nil {
		return time.Time{}, err
	}
	prevLHA := signedLHA(prevEph, prevPosition.lon)

	type bracket struct{ lo, hi time.Time }
	brackets := make([]bracket, 0, 2)
	for at := start.Add(step); !at.After(reference.Add(meridienneSearchSpan)); at = at.Add(step) {
		pos := meridiennePositionAt(req, reference, at)
		eph, ephErr := Ephemerides(body, at)
		if ephErr != nil {
			return time.Time{}, ephErr
		}
		lha := signedLHA(eph, pos.lon)
		if prevLHA <= 0 && lha >= 0 {
			brackets = append(brackets, bracket{lo: prevTime, hi: at})
		}
		prevTime, prevLHA = at, lha
	}
	if len(brackets) == 0 {
		return time.Time{}, fmt.Errorf("transit au méridien introuvable dans les 18 heures autour de l'heure de la position")
	}
	selected := brackets[0]
	for _, candidate := range brackets[1:] {
		if math.Abs(candidate.lo.Sub(reference).Seconds()) < math.Abs(selected.lo.Sub(reference).Seconds()) {
			selected = candidate
		}
	}

	lo, hi := selected.lo, selected.hi
	for range 40 {
		mid := lo.Add(hi.Sub(lo) / 2)
		pos := meridiennePositionAt(req, reference, mid)
		eph, ephErr := Ephemerides(body, mid)
		if ephErr != nil {
			return time.Time{}, ephErr
		}
		if signedLHA(eph, pos.lon) < 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return lo.Add(hi.Sub(lo) / 2), nil
}

func meridienneHsForAltitude(e Ephemeride, hc float64, req MeridienneRequest) *float64 {
	if hc < -1 || hc > 90 {
		return nil
	}
	sd := 0.0
	if e.Corps.Type == TypeSoleil || e.Corps.Type == TypeLune {
		switch req.Limb {
		case string(LimbeInferieur):
			sd = e.SD
		case string(LimbeSuperieur):
			sd = -e.SD
		}
	}
	dip := Depression(req.EyeHeight)
	hs := hc
	for range 6 {
		haMin := hs*60 - req.IndexError - req.Collimation + req.Extra - dip
		ha := haMin / 60
		if ha < 0 || ha > 90 {
			return nil
		}
		refraction := Refraction(ha, req.Temperature, req.Pressure)
		haTrueMin := haMin - refraction
		hApprox := (haTrueMin + sd) / 60 * math.Pi / 180
		hpRad := e.HP / 60 * math.Pi / 180
		parallax := math.Asin(math.Sin(hpRad)*math.Cos(hApprox)) * 180 / math.Pi * 60
		ho := (haTrueMin + sd + parallax) / 60
		correction := hc - ho
		hs += correction
		if math.Abs(correction) < 1e-8 {
			break
		}
	}
	if !finiteMeridienne(hs) || hs < 0 || hs > 90 {
		return nil
	}
	return &hs
}

func meridienneEqualAltitudePassages(samples []meridienneSample, transit time.Time, transitHs *float64, drops []float64) []meridiennePassage {
	if transitHs == nil {
		return nil
	}
	passages := make([]meridiennePassage, 0, 4)
	for _, drop := range drops {
		target := *transitHs - drop
		var before, after *time.Time
		for i := 0; i+1 < len(samples); i++ {
			a, b := samples[i], samples[i+1]
			if a.Hs == nil || b.Hs == nil || (*a.Hs-target)*(*b.Hs-target) > 0 {
				continue
			}
			denominator := *b.Hs - *a.Hs
			if math.Abs(denominator) < 1e-12 {
				continue
			}
			fraction := (target - *a.Hs) / denominator
			aTime, errA := time.Parse(time.RFC3339, a.UTC)
			bTime, errB := time.Parse(time.RFC3339, b.UTC)
			if errA != nil || errB != nil {
				continue
			}
			crossing := aTime.Add(time.Duration(float64(bTime.Sub(aTime)) * fraction))
			if crossing.Before(transit) {
				value := crossing
				before = &value
			} else if crossing.After(transit) && after == nil {
				value := crossing
				after = &value
			}
		}
		if before == nil || after == nil {
			continue
		}
		mean := before.Add(after.Sub(*before) / 2)
		passages = append(passages, meridiennePassage{
			DropDegrees: drop, TargetHs: target,
			BeforeUTC: before.Format(time.RFC3339Nano), AfterUTC: after.Format(time.RFC3339Nano),
			MeanUTC: mean.Format(time.RFC3339Nano),
		})
	}
	return passages
}

func latitudeFromMeridianAltitude(ho, dec, estimatedLat float64) *float64 {
	zenithDistance := 90 - ho
	candidates := []float64{dec + zenithDistance, dec - zenithDistance}
	var selected *float64
	for _, candidate := range candidates {
		if candidate < -90 || candidate > 90 {
			continue
		}
		if selected == nil || math.Abs(candidate-estimatedLat) < math.Abs(*selected-estimatedLat) {
			value := candidate
			selected = &value
		}
	}
	return selected
}
