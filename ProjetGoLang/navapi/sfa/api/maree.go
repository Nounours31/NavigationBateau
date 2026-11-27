package api

import (
	"fmt"
	"log/slog"
	"math"
	"navapi/sfa/types"
	"sfalogger/sfa/logger"
	"time"
)

type PointMaree struct {
	Heure   types.DateHeure
	Hauteur float64
}

func (this *PointMaree) String() string {
	return fmt.Sprintf("[H:%s - h:%.2f]", this.Heure.String(), this.Hauteur)
}

var _logger slog.Logger = logger.LoggerFactoryGetLogger("api-maree", slog.LevelDebug)

var evolutionDesDz []float64 = []float64{0, 1, 3, 6, 9, 11, 12}
var nbHeureAssocieeAuxDz []float64 = []float64{0, 1, 2, 3, 4, 5, 6}
var evolutionDesDzParHeure []float64 = []float64{1, 2, 3, 3, 2, 1}

func MareePourUneHauteurDonnee(p1, p2 PointMaree, hauteurCherchee float64) types.DateHeure {
	x, err := MareePourUneHauteurDonnee_douzieme(p1, p2, hauteurCherchee)
	if err != nil {
		return *types.NewDateHeure()
	}
	return *x
}

func MareePourUneHauteurDonnee_douzieme(p1, p2 PointMaree, hauteurCherchee float64) (*types.DateHeure, error) {
	var retour types.DateHeure = types.DateHeure{}

	heureMaree := math.Abs(p2.Heure.Interval(p1.Heure).Hours()) / 6.0
	marnage := p2.Hauteur - p1.Hauteur
	if math.Abs(marnage) > 100.0 {
		return nil, fmt.Errorf("marnage > 100")
	}
	if math.Abs(marnage) < .01 {
		return nil, fmt.Errorf("mar < 0")
	}
	douzieme := math.Abs(marnage / 12.0)
	nbDouzieme := math.Abs((hauteurCherchee - p1.Hauteur) / douzieme)
	_logger.Debug(fmt.Sprintf("HeureMaree:%.2f - Marnage:%.2f - Douzieme:%.2f - NbDouzieme:%.2f", heureMaree, marnage, douzieme, nbDouzieme))
	if nbDouzieme < 0 {
		return nil, fmt.Errorf("nb Dz < 0")
	} else if nbDouzieme > 12 {
		return nil, fmt.Errorf("nb Dz > 12")
	} else if nbDouzieme < 0.01 {
		return types.NewDateHeure().Set(p1.Heure.Get()), nil
	} else if nbDouzieme > 11.99 {
		return types.NewDateHeure().Set(p2.Heure.Get()), nil
	}

	indiceEvolution := -1
	for i, val := range evolutionDesDz {
		if nbDouzieme <= val {
			indiceEvolution = i - 1
			break
		}
	}
	nbHeureMareePleineParcourue := nbHeureAssocieeAuxDz[indiceEvolution]

	nbDouziemeDeHeureMareeEnCours := evolutionDesDzParHeure[indiceEvolution]
	NbDzRestantAFaireSurHeureMareeCourante := nbDouzieme - evolutionDesDz[indiceEvolution]
	nbHeureMareeParcourueSurCeDz := NbDzRestantAFaireSurHeureMareeCourante / nbDouziemeDeHeureMareeEnCours

	nbHeureMareeTotale := nbHeureMareePleineParcourue + nbHeureMareeParcourueSurCeDz

	var deltaHeure time.Duration = time.Duration(heureMaree * nbHeureMareeTotale * float64(time.Hour))
	var heureObtenue time.Time = p1.Heure.Get().Add(deltaHeure)

	_logger.Debug(fmt.Sprintf("nbHeureMareeTotale: %f - nbHeureMareePleineParcourue:%.2f - nbDouziemeDeHeureMareeEnCours:%.2f - NbDzRestantAFaireSurHeureMareeCourante:%.2f - nbHeureMareeParcourueSurCeDz:%.2f",
		nbHeureMareeTotale, nbHeureMareePleineParcourue, nbDouziemeDeHeureMareeEnCours, NbDzRestantAFaireSurHeureMareeCourante, nbHeureMareeParcourueSurCeDz))

	retour.Set(heureObtenue)
	_logger.Debug(fmt.Sprintf("heure:: %s", retour.String()))

	return &retour, nil
}

// TideHeight calcule la hauteur d'eau à un instant donné t entre deux extrêmes consécutifs.
// Fonctionne aussi bien en marée montante (start = BM, end = PM) que descendante (start = PM, end = BM).
func TideHeight(start, end PointMaree, t types.DateHeure) (float64, error) {
	if !end.Heure.Get().After(start.Heure.Get()) {
		return 0, fmt.Errorf("%s", "l'heure de fin doit être postérieure à l'heure de début")
	}
	if t.Get().Before(start.Heure.Get()) || t.Get().After(end.Heure.Get()) {
		return 0, fmt.Errorf("%s", "l'instant t doit être compris entre start et end")
	}

	duration := end.Heure.Get().Sub(start.Heure.Get()).Seconds()
	elapsed := t.Get().Sub(start.Heure.Get()).Seconds()

	// Différence signée : positive en montant, négative en descendant
	deltaH := end.Hauteur - start.Hauteur

	height := start.Hauteur + (deltaH/2.0)*(1.0-math.Cos(math.Pi*elapsed/duration))
	return height, nil
}

// TimeForHeight calcule l'instant correspondant à une hauteur cible entre start et end (fonction réciproque).
// TideForHeight calcule l'instant où la marée atteint hauteurCherchee entre p1 et p2.
// p1 et p2 sont les extrêmes d'une demi-période cosinusoïdale.
func TimeForHeight(start, end PointMaree, targetHeight float64) (*types.DateHeure, error) {
	if !end.Heure.Get().After(start.Heure.Get()) {
		return nil, fmt.Errorf("l'heure de fin doit être postérieure à l'heure de début")
	}
	if math.IsNaN(start.Hauteur) || math.IsInf(start.Hauteur, 0) ||
		math.IsNaN(end.Hauteur) || math.IsInf(end.Hauteur, 0) ||
		math.IsNaN(targetHeight) || math.IsInf(targetHeight, 0) {
		return nil, fmt.Errorf("les hauteurs doivent être des nombres finis")
	}

	minH := math.Min(start.Hauteur, end.Hauteur)
	maxH := math.Max(start.Hauteur, end.Hauteur)

	if targetHeight < minH || targetHeight > maxH {
		return nil, fmt.Errorf("la hauteur cible est hors du marnage")
	}

	deltaH := end.Hauteur - start.Hauteur
	if deltaH == 0 {
		return nil, fmt.Errorf("les hauteurs de départ et de fin doivent être différentes")
	}

	if targetHeight == start.Hauteur {
		return types.NewDateHeure().Set(start.Heure.Get()), nil
	}
	if targetHeight == end.Hauteur {
		return types.NewDateHeure().Set(end.Heure.Get()), nil
	}

	// Résolution de cos(pi * elapsed / duration) = 1 - 2*(target - start)/deltaH
	cosVal := 1.0 - 2.0*(targetHeight-start.Hauteur)/deltaH
	// Sécurité contre les imprécisions flottantes hors [-1, 1]
	cosVal = math.Max(-1.0, math.Min(1.0, cosVal))

	ratio := math.Acos(cosVal) / math.Pi
	duration := end.Heure.Get().Sub(start.Heure.Get())
	elapsed := time.Duration(float64(duration) * ratio)

	return types.NewDateHeure().Set(start.Heure.Get().Add(elapsed)), nil
}
