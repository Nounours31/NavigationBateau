package api

import (
	"fmt"
	"math"
	"sort"
	"time"
)

const (
	ho249HcMinimum = 15.0
	ho249HcMaximum = 65.0
	ho249MaxStars  = 5
)

// EtoileHO249 contient la position calculée d'une étoile sélectionnée de HO 249, volume 1.
type EtoileHO249 struct {
	Corps Corps
	Hc    float64
	Zn    float64
}

// EtoilesHO249 propose au plus cinq étoiles sélectionnées dont Hc est comprise entre 15° et 65°.
// Le choix maximise la répartition des azimuts pour améliorer la géométrie du point; la
// luminosité sert de départage. Polaris est exclue. La sélection dépend de la position et de
// l'instant UTC, sans vérifier l'obscurité du ciel ni la proximité du Soleil.
// Sources : https://aa.usno.navy.mil/data/Nav_Star_Chart et https://aa.usno.navy.mil/data/celnav.
func EtoilesHO249(lat, lon float64, utc time.Time) ([]EtoileHO249, error) {
	if err := validateHO249Position(lat, lon); err != nil {
		return nil, err
	}

	var result []EtoileHO249
	for _, corps := range ListeCorps() {
		if corps.Type != TypeEtoile || corps.Numero < 1 || corps.Numero > 57 {
			continue
		}
		e, err := Ephemerides(corps, utc)
		if err != nil {
			return nil, fmt.Errorf("éphéméride de %s : %w", corps.Nom, err)
		}
		_, hc, zn := HauteurAzimut(lat, lon, e)
		if hc < ho249HcMinimum || hc > ho249HcMaximum {
			continue
		}
		result = append(result, EtoileHO249{Corps: corps, Hc: hc, Zn: zn})
	}
	return selectHO249Stars(result), nil
}

func selectHO249Stars(candidates []EtoileHO249) []EtoileHO249 {
	if len(candidates) <= ho249MaxStars {
		selected := append([]EtoileHO249(nil), candidates...)
		sortHO249StarsByAzimuth(selected)
		return selected
	}

	directions := make([]struct{ x, y float64 }, len(candidates))
	for i, candidate := range candidates {
		angle := 2 * candidate.Zn * math.Pi / 180
		directions[i].x = math.Cos(angle)
		directions[i].y = math.Sin(angle)
	}

	var current, best [ho249MaxStars]int
	bestSpread := math.Inf(1)
	bestMagnitude := math.Inf(1)
	var choose func(start, depth int, x, y, magnitude float64)
	choose = func(start, depth int, x, y, magnitude float64) {
		if depth == ho249MaxStars {
			spread := x*x + y*y
			if spread < bestSpread-1e-12 ||
				(math.Abs(spread-bestSpread) <= 1e-12 && magnitude < bestMagnitude) {
				bestSpread = spread
				bestMagnitude = magnitude
				copy(best[:], current[:])
			}
			return
		}

		remaining := ho249MaxStars - depth
		for i := start; i <= len(candidates)-remaining; i++ {
			current[depth] = i
			choose(i+1, depth+1,
				x+directions[i].x,
				y+directions[i].y,
				magnitude+candidates[i].Corps.Magnitude)
		}
	}
	choose(0, 0, 0, 0, 0)

	selected := make([]EtoileHO249, ho249MaxStars)
	for i, index := range best {
		selected[i] = candidates[index]
	}
	sortHO249StarsByAzimuth(selected)
	return selected
}

func sortHO249StarsByAzimuth(stars []EtoileHO249) {
	sort.Slice(stars, func(i, j int) bool {
		if stars[i].Zn == stars[j].Zn {
			return stars[i].Corps.Numero < stars[j].Corps.Numero
		}
		return stars[i].Zn < stars[j].Zn
	})
}

func validateHO249Position(lat, lon float64) error {
	if math.IsNaN(lat) || math.IsInf(lat, 0) || lat < -90 || lat > 90 {
		return fmt.Errorf("latitude %.4f hors limites (-90 .. 90)", lat)
	}
	if math.IsNaN(lon) || math.IsInf(lon, 0) || lon < -180 || lon > 180 {
		return fmt.Errorf("longitude %.4f hors limites (-180 .. 180)", lon)
	}
	return nil
}
