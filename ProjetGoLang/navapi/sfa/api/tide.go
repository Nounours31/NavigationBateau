package api

import (
	"fmt"
	"math"
	"time"
)

// ---------------------------------------------------------------------------
// Calcul de marée entre deux extrema consécutifs (PM puis BM, ou BM puis PM).
//
// Deux modèles de courbe :
//   - sinusoïdale : h(t) = moyenne + (h1-h2)/2 * cos(pi * t / T)
//   - règle des douzièmes : 1/12, 2/12, 3/12, 3/12, 2/12, 1/12 du marnage par sixième de durée
// ---------------------------------------------------------------------------

const (
	minTideDuration = 60.0  // minutes : en dessous, saisie manifestement fausse
	maxTideDuration = 720.0 // minutes
	warnMinDuration = 240.0 // 4 h
	warnMaxDuration = 540.0 // 9 h
	curveSamples    = 120

	// Pression atmosphérique : les hauteurs de l'annuaire sont données à 1013 hPa.
	// Correction estimée : dh (cm) ≈ 1013 - P (hPa), soit (1013 - P) / 100 en mètres.
	standardPressure = 1013.0
	minPressure      = 850.0
	maxPressure      = 1100.0
)

// pressureCorrection renvoie la correction de hauteur d'eau (en mètres) pour une pression en hPa :
// une basse pression fait monter le niveau (+1 cm par hPa sous 1013), une haute pression le fait baisser.
func pressureCorrection(hPa float64) float64 {
	return (standardPressure - hPa) / 100
}

// Cumul des douzièmes à la fin de chaque sixième de la durée.
var twelfths = [7]float64{0, 1, 3, 6, 9, 11, 12}

// ---------------- DTO ----------------

type tideExtreme struct {
	Time   string  `json:"time"`   // "HH:MM"
	Height float64 `json:"height"` // mètres
	Kind   string  `json:"kind"`   // "high" | "low"
}

type tideQuery struct {
	Mode   string   `json:"mode"`             // "time" (heure -> hauteur) | "height" (hauteur -> heure)
	Time   string   `json:"time,omitempty"`   // "HH:MM" si mode == "time"
	Height *float64 `json:"height,omitempty"` // mètres si mode == "height"
}

type tideRequest struct {
	First  tideExtreme `json:"first"`
	Second tideExtreme `json:"second"`
	Query  tideQuery   `json:"query"`
	// Pression atmosphérique en hPa (optionnelle, 1013 par défaut = aucune correction).
	Pressure *float64 `json:"pressure,omitempty"`
}

// tideValue : un résultat pour un modèle de courbe.
type tideValue struct {
	Time      string  `json:"time"`      // "HH:MM"
	DayOffset int     `json:"dayOffset"` // 0 = même jour que la 1re marée, 1 = lendemain
	Elapsed   float64 `json:"elapsed"`   // minutes écoulées depuis la 1re marée
	Height    float64 `json:"height"`    // mètres
}

type tideCurvePoint struct {
	Elapsed float64 `json:"t"`     // minutes depuis la 1re marée
	Sine    float64 `json:"sine"`  // hauteur sinusoïdale
	Dozen   float64 `json:"dozen"` // hauteur règle des douzièmes
}

// dozenHour : une "heure de marée" (un sixième de l'intervalle) du tableau 1-2-3-3-2-1.
type dozenHour struct {
	Index     int     `json:"index"`     // 1..6
	Start     string  `json:"start"`     // heure de début "HH:MM"
	End       string  `json:"end"`       // heure de fin "HH:MM"
	Twelfths  int     `json:"twelfths"`  // douzièmes ajoutés pendant cette heure (1,2,3,3,2,1)
	Cumul     int     `json:"cumul"`     // cumul de douzièmes à la fin de cette heure
	HeightEnd float64 `json:"heightEnd"` // hauteur en fin d'heure (m)
	Current   bool    `json:"current"`   // heure de marée contenant le point calculé
}

// dozenLesson : toutes les étapes de la règle des douzièmes, à des fins d'enseignement.
type dozenLesson struct {
	IntervalMin     float64     `json:"intervalMin"`     // I : intervalle entre les deux étales (min)
	TideHourMin     float64     `json:"tideHourMin"`     // I / 6 : "heure de marée" (min)
	Range           float64     `json:"range"`           // marnage (m)
	Twelfth         float64     `json:"twelfth"`         // un douzième = marnage / 12 (m)
	Sign            int         `json:"sign"`            // +1 montante, -1 descendante
	Hours           []dozenHour `json:"hours"`           // tableau des 6 heures de marée
	ElapsedMin      float64     `json:"elapsedMin"`      // temps écoulé depuis la 1re marée (min)
	FullHours       int         `json:"fullHours"`       // heures de marée complètes écoulées
	PartFraction    float64     `json:"partFraction"`    // fraction écoulée de l'heure de marée en cours (0..1)
	CurrentHour     int         `json:"currentHour"`     // n° (1..6) de l'heure de marée en cours
	CurrentTwelfths int         `json:"currentTwelfths"` // douzièmes de l'heure de marée en cours
	TwelfthsBefore  int         `json:"twelfthsBefore"`  // douzièmes des heures complètes
	TwelfthsPartial float64     `json:"twelfthsPartial"` // douzièmes de la fraction en cours
	TwelfthsTotal   float64     `json:"twelfthsTotal"`   // total des douzièmes
	HourlyVariation float64     `json:"hourlyVariation"` // variation de hauteur sur l'heure de marée en cours (m)
	Variation       float64     `json:"variation"`       // variation totale depuis la 1re marée (m)
	Height          float64     `json:"height"`          // hauteur résultante de l'annuaire, sans correction de pression (m)
	Pressure        float64     `json:"pressure"`        // pression utilisée (hPa)
	Correction      float64     `json:"correction"`      // correction de pression (m)
	HeightFinal     float64     `json:"heightFinal"`     // hauteur après correction de pression (m)
}

type tideResponse struct {
	Mode       string           `json:"mode"`
	Sine       tideValue        `json:"sine"`
	Dozen      tideValue        `json:"dozen"`
	Duration   float64          `json:"durationMin"` // minutes entre les 2 extrema
	Range      float64          `json:"range"`       // marnage partiel (m)
	Pressure   float64          `json:"pressure"`    // pression atmosphérique utilisée (hPa)
	Correction float64          `json:"correction"`  // correction de pression (m), déjà incluse dans les hauteurs ci-dessous
	Mean       float64          `json:"mean"`        // niveau de mi-marée, corrigé (m)
	MeanTime   string           `json:"meanTime"`    // heure de mi-marée (sinusoïde)
	Rising     bool             `json:"rising"`      // true : marée montante (flot)
	FirstTime  string           `json:"firstTime"`
	SecondTime string           `json:"secondTime"`
	SecondDay  int              `json:"secondDayOffset"`
	Curve      []tideCurvePoint `json:"curve"`
	Lesson     *dozenLesson     `json:"lesson"`
	Warnings   []string         `json:"warnings,omitempty"`
}

// TideExtreme describes one high or low water.
type TideExtreme = tideExtreme

// TideQuery selects whether a tide calculation returns a height or a time.
type TideQuery = tideQuery

// TideRequest contains the extrema and requested value for a tide calculation.
type TideRequest = tideRequest

// TideValue is a calculated time and height for one tide model.
type TideValue = tideValue

// TideCurvePoint contains both model heights at one point in the tide curve.
type TideCurvePoint = tideCurvePoint

// TideResponse contains the results from both tide models.
type TideResponse = tideResponse

// ComputeTide estimates the water height or the time at a requested height.
func ComputeTide(req TideRequest) (*TideResponse, error) {
	return computeTide(req)
}

func computeTide(req tideRequest) (*tideResponse, error) {
	t1, err := parseClock(req.First.Time)
	if err != nil {
		return nil, fmt.Errorf("heure de la 1re marée : %w", err)
	}
	t2, err := parseClock(req.Second.Time)
	if err != nil {
		return nil, fmt.Errorf("heure de la 2e marée : %w", err)
	}
	if err := checkHeight(req.First.Height, "1re marée"); err != nil {
		return nil, err
	}
	if err := checkHeight(req.Second.Height, "2e marée"); err != nil {
		return nil, err
	}
	if err := checkKinds(req.First, req.Second); err != nil {
		return nil, err
	}

	pressure := standardPressure
	if req.Pressure != nil {
		pressure = *req.Pressure
		if math.IsNaN(pressure) || math.IsInf(pressure, 0) || pressure < minPressure || pressure > maxPressure {
			return nil, fmt.Errorf("pression atmosphérique %.1f hPa hors limites (%.0f .. %.0f hPa)", pressure, minPressure, maxPressure)
		}
	}
	corr := pressureCorrection(pressure)

	// La 2e marée est la suivante : si son heure est <= à la première, c'est le lendemain.
	if t2 <= t1 {
		t2 += 1440
	}
	T := t2 - t1
	if T < minTideDuration || T > maxTideDuration {
		return nil, fmt.Errorf("durée entre les deux marées incohérente : %s (attendu entre 1 h et 12 h)", fmtDuration(T))
	}

	h1, h2 := req.First.Height, req.Second.Height
	resp := &tideResponse{
		Mode:       req.Query.Mode,
		Duration:   T,
		Range:      math.Abs(h1 - h2),
		Pressure:   pressure,
		Correction: corr,
		Mean:       (h1+h2)/2 + corr,
		MeanTime:   fmtClock(t1 + T/2),
		Rising:     h2 > h1,
		FirstTime:  fmtClock(t1),
		SecondTime: fmtClock(t2),
		SecondDay:  int(t2) / 1440,
	}
	if T < warnMinDuration || T > warnMaxDuration {
		resp.Warnings = append(resp.Warnings,
			fmt.Sprintf("Durée de %s entre les deux marées : inhabituelle (environ 6 h 12 min en général).", fmtDuration(T)))
	}

	switch req.Query.Mode {
	case "time":
		q, err := parseClock(req.Query.Time)
		if err != nil {
			return nil, fmt.Errorf("heure demandée : %w", err)
		}
		dt, ok := elapsedWithin(q, t1, T)
		if !ok {
			return nil, fmt.Errorf("l'heure %s n'est pas comprise entre les deux marées (%s – %s)",
				fmtClock(q), fmtClock(t1), fmtClock(t2))
		}
		resp.Sine = tideValue{Height: sineHeight(h1, h2, T, dt) + corr}
		resp.Dozen = tideValue{Height: dozenHeight(h1, h2, T, dt) + corr}
		resp.Sine.fillTime(t1, dt)
		resp.Dozen.fillTime(t1, dt)

	case "height":
		if req.Query.Height == nil {
			return nil, fmt.Errorf("hauteur demandée manquante")
		}
		h := *req.Query.Height
		if err := checkHeight(h, "hauteur demandée"); err != nil {
			return nil, err
		}
		// La hauteur saisie est une hauteur d'eau réelle (pression comprise) : on la ramène
		// à la hauteur équivalente de l'annuaire (1013 hPa) avant de chercher l'heure.
		hPred := h - corr
		lo, hi := math.Min(h1, h2), math.Max(h1, h2)
		if hPred < lo-1e-9 || hPred > hi+1e-9 {
			msg := fmt.Sprintf("la hauteur %.2f m n'est pas atteinte entre les deux marées (de %.2f m à %.2f m)", h, lo+corr, hi+corr)
			if corr != 0 {
				msg += fmt.Sprintf(", pression de %.0f hPa comprise (correction %+.2f m)", pressure, corr)
			}
			return nil, fmt.Errorf("%s", msg)
		}
		hPred = math.Max(lo, math.Min(hi, hPred))
		dtS := sineTime(h1, h2, T, hPred)
		dtD := dozenTime(h1, h2, T, hPred)
		resp.Sine = tideValue{Height: hPred + corr}
		resp.Dozen = tideValue{Height: hPred + corr}
		resp.Sine.fillTime(t1, dtS)
		resp.Dozen.fillTime(t1, dtD)

	default:
		return nil, fmt.Errorf("mode inconnu %q (attendu : \"time\" ou \"height\")", req.Query.Mode)
	}

	resp.Lesson = buildDozenLesson(t1, h1, h2, T, resp.Dozen.Elapsed)
	resp.Lesson.Pressure = pressure
	resp.Lesson.Correction = corr
	resp.Lesson.HeightFinal = resp.Lesson.Height + corr

	// Courbes corrigées de la pression (la correction décale toute la courbe).
	resp.Curve = make([]tideCurvePoint, 0, curveSamples+1)
	for i := 0; i <= curveSamples; i++ {
		dt := T * float64(i) / curveSamples
		resp.Curve = append(resp.Curve, tideCurvePoint{
			Elapsed: dt,
			Sine:    sineHeight(h1, h2, T, dt) + corr,
			Dozen:   dozenHeight(h1, h2, T, dt) + corr,
		})
	}
	return resp, nil
}

func (v *tideValue) fillTime(t1, dt float64) {
	abs := t1 + dt
	v.Elapsed = dt
	v.Time = fmtClock(abs)
	v.DayOffset = int(math.Round(abs)) / 1440
}

// ---------------- Modèles ----------------

// sineHeight : hauteur à dt minutes après la 1re marée (modèle sinusoïdal).
func sineHeight(h1, h2, T, dt float64) float64 {
	return (h1+h2)/2 + (h1-h2)/2*math.Cos(math.Pi*dt/T)
}

// sineTime : minutes après la 1re marée pour atteindre la hauteur h (inverse du précédent).
func sineTime(h1, h2, T, h float64) float64 {
	if h1 == h2 {
		return 0
	}
	c := (2*h - h1 - h2) / (h1 - h2)
	c = math.Max(-1, math.Min(1, c))
	return T / math.Pi * math.Acos(c)
}

// dozenHeight : règle des douzièmes (interpolation linéaire dans chaque sixième de la durée).
func dozenHeight(h1, h2, T, dt float64) float64 {
	seg := T / 6
	x := dt / seg
	i := int(math.Floor(x))
	if i < 0 {
		i = 0
	}
	if i > 5 {
		i = 5
	}
	frac := x - float64(i)
	f := (twelfths[i] + (twelfths[i+1]-twelfths[i])*frac) / 12
	return h1 + (h2-h1)*f
}

// buildDozenLesson décompose la règle des douzièmes pour le point situé à dt minutes
// après la 1re marée. Les valeurs sont cohérentes avec dozenHeight / dozenTime.
func buildDozenLesson(t1, h1, h2, T, dt float64) *dozenLesson {
	hm := T / 6 // heure de marée
	rng := math.Abs(h2 - h1)
	twelfth := rng / 12
	sign := 1
	if h2 < h1 {
		sign = -1
	}
	incs := [6]int{1, 2, 3, 3, 2, 1}

	x := dt / hm
	n := int(math.Floor(x))
	if n < 0 {
		n = 0
	}
	if n > 5 {
		n = 5 // dt == T : fin de la 6e heure
	}
	p := x - float64(n)

	before := int(twelfths[n])
	partial := p * float64(incs[n])
	total := float64(before) + partial

	hours := make([]dozenHour, 6)
	for i := 0; i < 6; i++ {
		hours[i] = dozenHour{
			Index:     i + 1,
			Start:     fmtClock(t1 + float64(i)*hm),
			End:       fmtClock(t1 + float64(i+1)*hm),
			Twelfths:  incs[i],
			Cumul:     int(twelfths[i+1]),
			HeightEnd: h1 + float64(sign)*twelfths[i+1]*twelfth,
			Current:   i == n,
		}
	}

	return &dozenLesson{
		IntervalMin:     T,
		TideHourMin:     hm,
		Range:           rng,
		Twelfth:         twelfth,
		Sign:            sign,
		Hours:           hours,
		ElapsedMin:      dt,
		FullHours:       n,
		PartFraction:    p,
		CurrentHour:     n + 1,
		CurrentTwelfths: incs[n],
		TwelfthsBefore:  before,
		TwelfthsPartial: partial,
		TwelfthsTotal:   total,
		HourlyVariation: float64(incs[n]) * twelfth,
		Variation:       total * twelfth,
		Height:          h1 + float64(sign)*total*twelfth,
	}
}

// dozenTime : inverse de dozenHeight.
func dozenTime(h1, h2, T, h float64) float64 {
	if h1 == h2 {
		return 0
	}
	target := (h - h1) / (h2 - h1) * 12 // en douzièmes, 0..12
	target = math.Max(0, math.Min(12, target))
	seg := T / 6
	for i := 0; i < 6; i++ {
		if target <= twelfths[i+1] {
			frac := (target - twelfths[i]) / (twelfths[i+1] - twelfths[i])
			return seg * (float64(i) + frac)
		}
	}
	return T
}

// ---------------- Utilitaires ----------------

// elapsedWithin renvoie les minutes écoulées entre t1 et l'heure q (éventuellement du lendemain)
// si elle tombe dans [0, T].
func elapsedWithin(q, t1, T float64) (float64, bool) {
	for k := 0.0; k <= 2; k++ {
		dt := q + k*1440 - t1
		if dt >= -1e-9 && dt <= T+1e-9 {
			return math.Max(0, math.Min(T, dt)), true
		}
	}
	return 0, false
}

func checkHeight(h float64, what string) error {
	if math.IsNaN(h) || math.IsInf(h, 0) {
		return fmt.Errorf("%s : hauteur non numérique", what)
	}
	if h < -5 || h > 25 {
		return fmt.Errorf("%s : hauteur %.2f m hors limites (-5 .. 25 m)", what, h)
	}
	return nil
}

func checkKinds(a, b tideExtreme) error {
	for _, e := range []tideExtreme{a, b} {
		if e.Kind != "high" && e.Kind != "low" {
			return fmt.Errorf("type de marée inconnu %q (attendu : \"high\" ou \"low\")", e.Kind)
		}
	}
	if a.Kind == b.Kind {
		return fmt.Errorf("les deux marées doivent être de types différents (une pleine mer et une basse mer)")
	}
	high, low := a, b
	if a.Kind == "low" {
		high, low = b, a
	}
	if high.Height <= low.Height {
		return fmt.Errorf("la pleine mer (%.2f m) doit être plus haute que la basse mer (%.2f m)", high.Height, low.Height)
	}
	return nil
}

// parseClock : "HH:MM" -> minutes depuis minuit.
func parseClock(s string) (float64, error) {
	t, err := time.Parse("15:04", s)
	if err != nil {
		return 0, fmt.Errorf("heure invalide %q (format HH:MM)", s)
	}
	return float64(t.Hour()*60 + t.Minute()), nil
}

// fmtClock : minutes depuis minuit (peut dépasser 1440) -> "HH:MM".
func fmtClock(minutes float64) string {
	total := int(math.Round(minutes))
	total = ((total % 1440) + 1440) % 1440
	return fmt.Sprintf("%02d:%02d", total/60, total%60)
}

func fmtDuration(minutes float64) string {
	total := int(math.Round(minutes))
	return fmt.Sprintf("%d h %02d min", total/60, total%60)
}
