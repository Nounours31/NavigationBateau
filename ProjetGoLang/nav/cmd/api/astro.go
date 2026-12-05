package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"time"

	"navapi/sfa/api"
)

// ---------------------------------------------------------------------------
// Onglet Astro : simple passerelle HTTP/JSON vers navapi (sfa/api/ephemerides.go et astro.go).
// Aucun calcul astronomique ici.
// ---------------------------------------------------------------------------

type astroCorpsDTO struct {
	ID          string  `json:"id"`
	Nom         string  `json:"nom"`
	Type        string  `json:"type"`
	Designation string  `json:"designation,omitempty"`
	Numero      int     `json:"numero,omitempty"`
	Magnitude   float64 `json:"magnitude,omitempty"`
}

func toCorpsDTO(c api.Corps) astroCorpsDTO {
	return astroCorpsDTO{
		ID: c.ID, Nom: c.Nom, Type: string(c.Type),
		Designation: c.Designation, Numero: c.Numero, Magnitude: c.Magnitude,
	}
}

// astroPositionRequest : position estimée (optionnelle) en degrés, Nord et Est positifs.
type astroPositionRequest struct {
	Lat *float64 `json:"lat,omitempty"`
	Lon *float64 `json:"lon,omitempty"`
}

type astroEphemerisRequest struct {
	Corps string `json:"corps"`
	UTC   string `json:"utc,omitempty"` // vide = maintenant
	astroPositionRequest
}

type astroEtoilesHO249Request struct {
	UTC string `json:"utc"`
	astroPositionRequest
}

type astroPositionResult struct {
	Lat      float64 `json:"lat"`
	Lon      float64 `json:"lon"`
	LHA      float64 `json:"lha"`
	LHAAries float64 `json:"lhaAries"`
	Hc       float64 `json:"hc"`
	Zn       float64 `json:"zn"`
}

type astroEphemerisResponse struct {
	Corps    astroCorpsDTO        `json:"corps"`
	UTC      string               `json:"utc"`
	DeltaT   float64              `json:"deltaT"`
	GHA      float64              `json:"gha"`
	SHA      float64              `json:"sha"`
	RA       float64              `json:"ra"`
	Dec      float64              `json:"dec"`
	D        float64              `json:"d"`
	SD       float64              `json:"sd"`
	HP       float64              `json:"hp"`
	EqT      *float64             `json:"eqt,omitempty"`
	GHAAries float64              `json:"ghaAries"`
	Distance float64              `json:"distance,omitempty"`
	Position *astroPositionResult `json:"position,omitempty"`
}

type astroEtoileHO249DTO struct {
	Corps astroCorpsDTO `json:"corps"`
	Hc    float64       `json:"hc"`
	Zn    float64       `json:"zn"`
}

type astroEtoileHO249CrepusculeDTO struct {
	UTC     string                `json:"utc"`
	Etoiles []astroEtoileHO249DTO `json:"etoiles"`
}

type astroEtoilesHO249CrepusculesDTO struct {
	Matin *astroEtoileHO249CrepusculeDTO `json:"matin"`
	Soir  *astroEtoileHO249CrepusculeDTO `json:"soir"`
}

type astroEtoilesHO249Response struct {
	UTC         string                          `json:"utc"`
	Lat         float64                         `json:"lat"`
	Lon         float64                         `json:"lon"`
	Crepuscules astroEtoilesHO249CrepusculesDTO `json:"crepuscules"`
}

type astroSightRequest struct {
	Corps       string  `json:"corps"`
	UTC         string  `json:"utc"`
	Hs          float64 `json:"hs"`          // degrés décimaux
	IndexError  float64 `json:"indexError"`  // minutes d'arc
	Collimation float64 `json:"collimation"` // minutes d'arc
	Extra       float64 `json:"extra"`       // minutes d'arc
	EyeHeight   float64 `json:"eyeHeight"`   // mètres
	Temperature float64 `json:"temperature"` // °C
	Pressure    float64 `json:"pressure"`    // hPa
	Limb        string  `json:"limb"`        // inferieur | superieur | centre
	astroPositionRequest
}

type astroSightResponse struct {
	Ephemeris        astroEphemerisResponse `json:"ephemeris"`
	Hs               float64                `json:"hs"`
	IndexCorr        float64                `json:"indexCorr"`
	CollimationCorr  float64                `json:"collimationCorr"`
	ExtraCorr        float64                `json:"extraCorr"`
	Dip              float64                `json:"dip"`
	Ha               float64                `json:"ha"`
	Refraction       float64                `json:"refraction"`
	SemiDiameter     float64                `json:"semiDiameter"`
	Parallax         float64                `json:"parallax"`
	Ho               float64                `json:"ho"`
	Limb             string                 `json:"limb"`
	Pressure         float64                `json:"pressure"`
	Temperature      float64                `json:"temperature"`
	Intercept        *float64               `json:"intercept,omitempty"` // milles nautiques
	InterceptSense   string                 `json:"interceptSense,omitempty"`
	Warnings         []string               `json:"warnings,omitempty"`
	WithPosition     bool                   `json:"withPosition"`
	PositionComputed *astroPositionResult   `json:"position,omitempty"`
}

// handleAstroCorps : GET /api/astro/corps — les 64 corps disponibles.
func handleAstroCorps(w http.ResponseWriter, _ *http.Request) {
	corps := api.ListeCorps()
	out := make([]astroCorpsDTO, 0, len(corps))
	for _, c := range corps {
		out = append(out, toCorpsDTO(c))
	}
	writeJSON(w, out)
}

// handleAstroEtoilesHO249 : POST /api/astro/etoiles-ho249.
func handleAstroEtoilesHO249(w http.ResponseWriter, r *http.Request) {
	var req astroEtoilesHO249Request
	if !decodeBody(w, r, &req) {
		return
	}
	lat, lon, hasPos, err := readPosition(req.astroPositionRequest)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !hasPos {
		writeError(w, http.StatusUnprocessableEntity, "la latitude et la longitude sont requises")
		return
	}
	if req.UTC == "" {
		writeError(w, http.StatusUnprocessableEntity, "la date/heure UTC est requise")
		return
	}
	utc, err := parseAstroTime(req.UTC)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	crepuscules, err := api.EtoilesHO249AuxCrepuscules(lat, lon, utc)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	out := astroEtoilesHO249Response{
		UTC: utc.Format(time.RFC3339Nano), Lat: lat, Lon: lon,
	}
	out.Crepuscules.Matin = toAstroEtoileHO249Crepuscule(crepuscules.Matin)
	out.Crepuscules.Soir = toAstroEtoileHO249Crepuscule(crepuscules.Soir)
	writeJSON(w, out)
}

func toAstroEtoilesHO249(etoiles []api.EtoileHO249) []astroEtoileHO249DTO {
	out := make([]astroEtoileHO249DTO, 0, len(etoiles))
	for _, etoile := range etoiles {
		out = append(out, astroEtoileHO249DTO{
			Corps: toCorpsDTO(etoile.Corps), Hc: etoile.Hc, Zn: etoile.Zn,
		})
	}
	return out
}

func toAstroEtoileHO249Crepuscule(crepuscule *api.EtoileHO249Crepuscule) *astroEtoileHO249CrepusculeDTO {
	if crepuscule == nil {
		return nil
	}
	return &astroEtoileHO249CrepusculeDTO{
		UTC:     crepuscule.UTC.Format(time.RFC3339Nano),
		Etoiles: toAstroEtoilesHO249(crepuscule.Etoiles),
	}
}

// handleAstroEphemerides : POST /api/astro/ephemerides
func handleAstroEphemerides(w http.ResponseWriter, r *http.Request) {
	var req astroEphemerisRequest
	if !decodeBody(w, r, &req) {
		return
	}
	corps, ok := api.CorpsParID(req.Corps)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("corps inconnu : %q", req.Corps))
		return
	}
	utc, err := parseAstroTime(req.UTC)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	lat, lon, hasPos, err := readPosition(req.astroPositionRequest)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	e, err := api.Ephemerides(corps, utc)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	resp := toEphemerisDTO(e, lat, lon, hasPos)
	if !finite(resp.GHA, resp.Dec, resp.SHA, resp.D) {
		writeError(w, http.StatusUnprocessableEntity, "résultat non défini")
		return
	}
	writeJSON(w, resp)
}

// handleAstroSight : POST /api/astro/visee — réduction d'une visée au sextant.
func handleAstroSight(w http.ResponseWriter, r *http.Request) {
	var req astroSightRequest
	if !decodeBody(w, r, &req) {
		return
	}
	corps, ok := api.CorpsParID(req.Corps)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, fmt.Sprintf("corps inconnu : %q", req.Corps))
		return
	}
	utc, err := parseAstroTime(req.UTC)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	lat, lon, hasPos, err := readPosition(req.astroPositionRequest)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if !finite(req.Hs, req.IndexError, req.Collimation, req.Extra, req.EyeHeight, req.Temperature, req.Pressure) {
		writeError(w, http.StatusBadRequest, "valeurs non numériques")
		return
	}

	res, err := api.ReductionVisee(api.Visee{
		Corps: corps, UTC: utc,
		Hs: req.Hs, ErreurIndex: req.IndexError, Collimation: req.Collimation, CorrectionDiverse: req.Extra,
		HauteurOeil: req.EyeHeight, Temperature: req.Temperature, Pression: req.Pressure,
		Limbe:        api.Limbe(req.Limb),
		AvecPosition: hasPos, Lat: lat, Lon: lon,
	})
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	out := astroSightResponse{
		Ephemeris: toEphemerisDTO(res.Ephemeride, lat, lon, hasPos),
		Hs:        res.Hs, IndexCorr: res.CorrIndex, CollimationCorr: res.CorrCollimation, ExtraCorr: res.CorrDiverse,
		Dip: res.Depression, Ha: res.Ha, Refraction: res.Refraction, SemiDiameter: res.DemiDiametre,
		Parallax: res.Parallaxe, Ho: res.Ho, Limb: string(res.LimbeApplique),
		Pressure: res.PressionUtilisee, Temperature: res.TemperatureUtilis,
		Warnings: res.Avertissements, WithPosition: res.AvecPosition,
	}
	if res.AvecPosition {
		out.PositionComputed = out.Ephemeris.Position
		in := res.Intercept
		out.Intercept = &in
		out.InterceptSense = res.InterceptTexte
	}
	if !finite(out.Ho, out.Ha) {
		writeError(w, http.StatusUnprocessableEntity, "résultat non défini")
		return
	}
	writeJSON(w, out)
}

// ---------------------------------------------------------------------------
// Utilitaires
// ---------------------------------------------------------------------------

func toEphemerisDTO(e api.Ephemeride, lat, lon float64, hasPos bool) astroEphemerisResponse {
	out := astroEphemerisResponse{
		Corps: toCorpsDTO(e.Corps), UTC: e.UTC.Format(time.RFC3339Nano), DeltaT: e.DeltaT,
		GHA: e.GHA, SHA: e.SHA, RA: e.RA, Dec: e.Dec, D: e.D, SD: e.SD, HP: e.HP,
		GHAAries: e.GHAAries, Distance: e.Distance,
	}
	if e.Corps.Type == api.TypeSoleil {
		eqt := e.EqT
		out.EqT = &eqt
	}
	if hasPos {
		lha, hc, zn := api.HauteurAzimut(lat, lon, e)
		out.Position = &astroPositionResult{
			Lat: lat, Lon: lon, LHA: lha, LHAAries: e.LHAAries(lon), Hc: hc, Zn: zn,
		}
	}
	return out
}

func readPosition(p astroPositionRequest) (lat, lon float64, ok bool, err error) {
	if p.Lat == nil && p.Lon == nil {
		return 0, 0, false, nil
	}
	if p.Lat == nil || p.Lon == nil {
		return 0, 0, false, fmt.Errorf("la position estimée demande la latitude et la longitude")
	}
	lat, lon = *p.Lat, *p.Lon
	if !finite(lat, lon) {
		return 0, 0, false, fmt.Errorf("coordonnées non numériques")
	}
	if math.Abs(lat) > 90 {
		return 0, 0, false, fmt.Errorf("latitude %.4f hors limites (-90 .. 90)", lat)
	}
	if lon < -180 || lon > 180 {
		return 0, 0, false, fmt.Errorf("longitude %.4f hors limites (-180 .. 180)", lon)
	}
	return lat, lon, true, nil
}

// parseAstroTime lit un instant UTC (RFC 3339 ou "AAAA-MM-JJTHH:MM:SS" interprété en UTC).
// Une chaîne vide désigne l'instant présent.
func parseAstroTime(s string) (time.Time, error) {
	if s == "" {
		return time.Now().UTC(), nil
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t.UTC(), nil
	}
	for _, layout := range []string{"2006-01-02T15:04:05", "2006-01-02T15:04"} {
		if t, err := time.ParseInLocation(layout, s, time.UTC); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("date/heure UTC invalide : %q", s)
}

func finite(values ...float64) bool {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return false
		}
	}
	return true
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide : "+err.Error())
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		fmt.Println("encodage de la réponse :", err)
	}
}
