package main

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"

	"navapi/sfa/api"
	"navapi/sfa/types"
)

// maxLat : au-delà, la loxodromie (projection de Mercator) n'a plus de sens numérique.
const maxLat = 89.5

const (
	defaultSamples = 64
	minSamples     = 8
	maxSamples     = 512
)

// ---------------------------------------------------------------------------
// DTO JSON (contrat avec le front). Les valeurs sont en degrés / milles nautiques.
// ---------------------------------------------------------------------------

type pointDTO struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type navRequest struct {
	Points  []pointDTO `json:"points"`
	Samples int        `json:"samples,omitempty"` // nb de points intermédiaires tracés par branche
}

type orthoDTO struct {
	DistanceNm float64    `json:"distanceNm"`
	DistanceKm float64    `json:"distanceKm"`
	InitialCap float64    `json:"initialCap"`
	FinalCap   float64    `json:"finalCap"`
	Vertex     pointDTO   `json:"vertex"`
	Waypoints  []pointDTO `json:"waypoints"` // 25 %, 50 %, 75 %
	Path       []pointDTO `json:"path"`      // tracé complet pour la carte
}

type loxoDTO struct {
	DistanceNm float64    `json:"distanceNm"`
	DistanceKm float64    `json:"distanceKm"`
	Cap        float64    `json:"cap"`
	Path       []pointDTO `json:"path"`
}

type legDTO struct {
	From   pointDTO `json:"from"`
	To     pointDTO `json:"to"`
	Ortho  orthoDTO `json:"ortho"`
	Loxo   loxoDTO  `json:"loxo"`
	GainNm float64  `json:"gainNm"` // loxo - ortho
}

type totalDTO struct {
	OrthoNm float64 `json:"orthoNm"`
	LoxoNm  float64 `json:"loxoNm"`
	GainNm  float64 `json:"gainNm"`
}

type navResponse struct {
	Legs  []legDTO `json:"legs"`
	Total totalDTO `json:"total"`
}

// ---------------------------------------------------------------------------
// Handler
// ---------------------------------------------------------------------------

// handleNavigation : POST /api/navigation
// Reçoit une liste ordonnée de points et renvoie, pour chaque branche
// (point i -> point i+1), les résultats orthodromiques et loxodromiques.
func handleNavigation(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req navRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "JSON invalide : "+err.Error())
		return
	}

	resp, err := computeNavigation(req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		fmt.Println("encodage de la réponse :", err)
	}
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// ---------------------------------------------------------------------------
// Calcul (s'appuie exclusivement sur navapi)
// ---------------------------------------------------------------------------

func computeNavigation(req navRequest) (*navResponse, error) {
	if len(req.Points) < 2 {
		return nil, fmt.Errorf("il faut au moins 2 points (reçu : %d)", len(req.Points))
	}

	samples := req.Samples
	if samples == 0 {
		samples = defaultSamples
	}
	if samples < minSamples || samples > maxSamples {
		return nil, fmt.Errorf("samples doit être compris entre %d et %d", minSamples, maxSamples)
	}

	positions := make([]*types.Position, len(req.Points))
	for i, p := range req.Points {
		pos, err := toPosition(p)
		if err != nil {
			return nil, fmt.Errorf("point %d : %w", i+1, err)
		}
		positions[i] = pos
	}

	resp := &navResponse{Legs: make([]legDTO, 0, len(positions)-1)}
	for i := 0; i < len(positions)-1; i++ {
		leg, err := computeLeg(positions[i], positions[i+1], req.Points[i], req.Points[i+1], samples)
		if err != nil {
			return nil, fmt.Errorf("branche %d -> %d : %w", i+1, i+2, err)
		}
		resp.Legs = append(resp.Legs, *leg)
		resp.Total.OrthoNm += leg.Ortho.DistanceNm
		resp.Total.LoxoNm += leg.Loxo.DistanceNm
	}
	resp.Total.GainNm = resp.Total.LoxoNm - resp.Total.OrthoNm
	return resp, nil
}

func computeLeg(p1, p2 *types.Position, d1, d2 pointDTO, samples int) (*legDTO, error) {
	res := api.CalculateNavigation(*p1, *p2)
	ortho := res.Ortho()
	loxo := res.Loxo()

	orthoDist := ortho.Distance()
	loxoDist := loxo.Distance()
	loxoCap := loxo.Cap()

	// --- Tracés pour la carte ---
	// Ortho : points intermédiaires régulièrement espacés sur le grand cercle.
	orthoPath := make([]pointDTO, 0, samples+2)
	orthoPath = append(orthoPath, d1)
	for _, wp := range api.IntermediatePoints(*p1, *p2, samples) {
		orthoPath = append(orthoPath, fromPosition(wp))
	}
	orthoPath = append(orthoPath, d2)

	// Loxo : on avance à cap constant par fractions de la distance totale.
	loxoPath := make([]pointDTO, 0, samples+2)
	loxoPath = append(loxoPath, d1)
	for i := 1; i <= samples; i++ {
		f := float64(i) / float64(samples+1)
		pos := api.Destination(*p1, loxoCap, types.Distance(float64(loxoDist)*f))
		loxoPath = append(loxoPath, fromPosition(pos))
	}
	loxoPath = append(loxoPath, d2)

	waypoints := make([]pointDTO, 0, 3)
	for _, wp := range ortho.Waypoints() {
		waypoints = append(waypoints, fromPosition(wp))
	}

	leg := &legDTO{
		From: d1,
		To:   d2,
		Ortho: orthoDTO{
			DistanceNm: orthoDist.Mn(),
			DistanceKm: orthoDist.Km(),
			InitialCap: ortho.InitialCap().Deg(),
			FinalCap:   ortho.FinalCap().Deg(),
			Vertex:     fromPosition(ortho.Vertex()),
			Waypoints:  waypoints,
			Path:       orthoPath,
		},
		Loxo: loxoDTO{
			DistanceNm: loxoDist.Mn(),
			DistanceKm: loxoDist.Km(),
			Cap:        loxoCap.Deg(),
			Path:       loxoPath,
		},
		GainNm: loxoDist.Mn() - orthoDist.Mn(),
	}

	// encoding/json refuse NaN / Inf : on les détecte pour renvoyer une erreur claire.
	for _, v := range []float64{
		leg.Ortho.DistanceNm, leg.Ortho.InitialCap, leg.Ortho.FinalCap,
		leg.Ortho.Vertex.Lat, leg.Ortho.Vertex.Lon,
		leg.Loxo.DistanceNm, leg.Loxo.Cap,
	} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("résultat non défini (points trop proches des pôles ou dégénérés)")
		}
	}
	return leg, nil
}

// toPosition valide et convertit un point JSON en types.Position.
// Les constructeurs de navapi paniquent sur des valeurs hors bornes : on valide avant
// et on protège par recover.
func toPosition(p pointDTO) (pos *types.Position, err error) {
	if math.IsNaN(p.Lat) || math.IsInf(p.Lat, 0) || math.IsNaN(p.Lon) || math.IsInf(p.Lon, 0) {
		return nil, fmt.Errorf("coordonnées non numériques")
	}
	if math.Abs(p.Lat) > maxLat {
		return nil, fmt.Errorf("latitude %.4f hors limites (|lat| <= %.1f)", p.Lat, maxLat)
	}
	if p.Lon < -180 || p.Lon > 180 {
		return nil, fmt.Errorf("longitude %.4f hors limites (-180 .. 180)", p.Lon)
	}

	defer func() {
		if r := recover(); r != nil {
			pos, err = nil, fmt.Errorf("coordonnées invalides : %v", r)
		}
	}()

	lat := types.NewLatitude().SetDeg(p.Lat)
	lon := types.NewLongitude().SetDeg(p.Lon)
	return types.NewPosition(lat, lon), nil
}

func fromPosition(p types.Position) pointDTO {
	return pointDTO{Lat: p.Latitude().Deg(), Lon: p.Longitude().Deg()}
}
