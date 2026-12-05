package api

// Calculs de navigation astronomique : réduction d'une hauteur mesurée au sextant,
// hauteur estimée (Hc), azimut (Zn) et droite de hauteur (intercept).
//
// Chaîne de correction d'une visée :
//
//	Hs  hauteur lue au sextant
//	Ha  = Hs + correction d'index + collimation + divers - dépression de l'horizon
//	Ho  = Ha - réfraction ± demi-diamètre (Soleil/Lune) + parallaxe en hauteur
//	a   = (Ho - Hc) × 60 : intercept en milles nautiques, positif « vers » le corps
//
// Les angles sont en degrés ; les corrections sont en minutes d'arc.

import (
	"fmt"
	"math"
	"time"
)

// Limbe observé pour le Soleil et la Lune.
type Limbe string

const (
	LimbeInferieur Limbe = "inferieur"
	LimbeSuperieur Limbe = "superieur"
	LimbeCentre    Limbe = "centre"
)

// Conditions atmosphériques de référence pour la réfraction.
const (
	PressionStandard    = 1010.0 // hPa
	TemperatureStandard = 10.0   // °C
)

// Visee regroupe les données saisies au moment d'une visée astronomique.
type Visee struct {
	Corps Corps
	UTC   time.Time

	Hs                float64 // hauteur lue au sextant (degrés)
	ErreurIndex       float64 // erreur d'index (minutes d'arc) : positive si l'instrument lit trop fort
	Collimation       float64 // erreur de collimation (minutes d'arc) : positive si elle fait lire trop fort
	CorrectionDiverse float64 // correction supplémentaire ajoutée telle quelle (minutes d'arc)
	HauteurOeil       float64 // hauteur de l'œil au-dessus de l'horizon (mètres)
	Temperature       float64 // °C, pour la réfraction
	Pression          float64 // hPa, pour la réfraction
	Limbe             Limbe   // limbe observé (Soleil et Lune uniquement)

	AvecPosition bool    // une position estimée est fournie
	Lat, Lon     float64 // position estimée (degrés, Nord et Est positifs)
}

// ResultatVisee détaille chaque étape de la réduction.
type ResultatVisee struct {
	Ephemeride Ephemeride

	Hs                float64 // degrés
	CorrIndex         float64 // minutes d'arc (déjà signée : ajoutée à Hs)
	CorrCollimation   float64 // minutes d'arc (signée)
	CorrDiverse       float64 // minutes d'arc (signée)
	Depression        float64 // minutes d'arc (soustraite)
	Ha                float64 // hauteur apparente, degrés
	Refraction        float64 // minutes d'arc (soustraite)
	DemiDiametre      float64 // minutes d'arc (signée : + limbe inférieur, - limbe supérieur)
	Parallaxe         float64 // minutes d'arc (ajoutée)
	Ho                float64 // hauteur observée corrigée, degrés
	LimbeApplique     Limbe
	Avertissements    []string
	AvecPosition      bool
	LHA, Hc, Zn       float64 // si AvecPosition
	Intercept         float64 // minutes d'arc = milles nautiques, positif « vers » le corps
	InterceptTexte    string  // "vers" ou "contre"
	PressionUtilisee  float64
	TemperatureUtilis float64
}

// HauteurAzimut calcule la hauteur estimée (Hc) et l'azimut vrai (Zn) d'un corps vu d'une
// position, à partir de son éphéméride. La longitude est positive à l'est.
func HauteurAzimut(lat, lon float64, e Ephemeride) (lha, hc, zn float64) {
	lha = e.LHA(lon)
	sinHc := ephSin(lat)*ephSin(e.Dec) + ephCos(lat)*ephCos(e.Dec)*ephCos(lha)
	hc = math.Asin(math.Max(-1, math.Min(1, sinHc))) / ephRad
	_, zn = azimutAngles(lat, lha, e.Dec)
	return lha, hc, zn
}

// Azimut calcule l'angle Z (0..180°) et l'azimut vrai Zn (0..360°).
func Azimut(lat, lon float64, e Ephemeride) (z, zn float64) {
	return azimutAngles(lat, e.LHA(lon), e.Dec)
}

func azimutAngles(lat, lha, dec float64) (z, zn float64) {
	sinLHA := ephSin(lha)
	cosAzimut := ephTan(dec)*ephCos(lat) - ephSin(lat)*ephCos(lha)
	z = math.Atan2(math.Abs(sinLHA), cosAzimut) / ephRad
	if lat < 0 {
		z = 180 - z
	}
	zn = ephNorm360(math.Atan2(-sinLHA, cosAzimut) / ephRad)
	return z, zn
}

// Depression de l'horizon en minutes d'arc pour une hauteur d'œil en mètres (1,76·√h).
func Depression(hauteurOeil float64) float64 {
	if hauteurOeil <= 0 {
		return 0
	}
	return 1.76 * math.Sqrt(hauteurOeil)
}

// Refraction astronomique en minutes d'arc pour une hauteur apparente ha (degrés),
// formule de Bennett corrigée de la pression (hPa) et de la température (°C).
func Refraction(ha, temperature, pression float64) float64 {
	r := 1 / ephTan(ha+7.31/(ha+4.4))
	return r * (pression / PressionStandard) * (283 / (273 + temperature))
}

// ReductionVisee corrige une hauteur de sextant et, si une position estimée est fournie,
// calcule l'azimut et l'intercept.
func ReductionVisee(v Visee) (ResultatVisee, error) {
	if math.IsNaN(v.Hs) || v.Hs < 0 || v.Hs > 90 {
		return ResultatVisee{}, fmt.Errorf("la hauteur lue au sextant doit être comprise entre 0° et 90° (reçu %.4f)", v.Hs)
	}
	if v.HauteurOeil < 0 || v.HauteurOeil > 100 {
		return ResultatVisee{}, fmt.Errorf("la hauteur de l'œil doit être comprise entre 0 et 100 m (reçu %.1f)", v.HauteurOeil)
	}
	if v.Pression <= 0 {
		v.Pression = PressionStandard
	}
	if v.Pression < 850 || v.Pression > 1100 {
		return ResultatVisee{}, fmt.Errorf("pression hors limites (850 à 1100 hPa) : %.0f", v.Pression)
	}
	if v.Temperature < -50 || v.Temperature > 60 {
		return ResultatVisee{}, fmt.Errorf("température hors limites (-50 à 60 °C) : %.0f", v.Temperature)
	}
	if v.AvecPosition && (math.Abs(v.Lat) > 90 || math.Abs(v.Lon) > 180) {
		return ResultatVisee{}, fmt.Errorf("position estimée hors limites")
	}

	e, err := Ephemerides(v.Corps, v.UTC)
	if err != nil {
		return ResultatVisee{}, err
	}

	r := ResultatVisee{
		Ephemeride: e, Hs: v.Hs,
		CorrIndex: -v.ErreurIndex, CorrCollimation: -v.Collimation, CorrDiverse: v.CorrectionDiverse,
		Depression:       Depression(v.HauteurOeil),
		PressionUtilisee: v.Pression, TemperatureUtilis: v.Temperature,
	}

	// Hauteur apparente.
	haMin := v.Hs*60 + r.CorrIndex + r.CorrCollimation + r.CorrDiverse - r.Depression
	r.Ha = haMin / 60
	if r.Ha < 0 {
		return ResultatVisee{}, fmt.Errorf("hauteur apparente négative (%.3f°) : le corps est sous l'horizon", r.Ha)
	}
	if r.Ha < 10 {
		r.Avertissements = append(r.Avertissements,
			"hauteur inférieure à 10° : la réfraction est incertaine, préférer une hauteur plus grande")
	}
	if r.Ha > 80 {
		r.Avertissements = append(r.Avertissements,
			"hauteur supérieure à 80° : visée imprécise (corps proche du zénith)")
	}

	// Réfraction.
	r.Refraction = Refraction(r.Ha, v.Temperature, v.Pression)
	haVraieMin := haMin - r.Refraction

	// Demi-diamètre : seulement pour le Soleil et la Lune.
	r.LimbeApplique = LimbeCentre
	if v.Corps.Type == TypeSoleil || v.Corps.Type == TypeLune {
		sd := e.SD
		if v.Corps.Type == TypeLune {
			// Augmentation du demi-diamètre de la Lune avec la hauteur (l'observateur s'en rapproche).
			sd *= 1 + ephSin(e.HP/60)*ephSin(r.Ha)
		}
		switch v.Limbe {
		case LimbeInferieur:
			r.DemiDiametre, r.LimbeApplique = sd, LimbeInferieur
		case LimbeSuperieur:
			r.DemiDiametre, r.LimbeApplique = -sd, LimbeSuperieur
		case LimbeCentre, "":
		default:
			return ResultatVisee{}, fmt.Errorf("limbe inconnu : %q", v.Limbe)
		}
	}

	// Parallaxe en hauteur : HP · cos(h).
	hApprochee := (haVraieMin + r.DemiDiametre) / 60
	r.Parallaxe = math.Asin(ephSin(e.HP/60)*ephCos(hApprochee)) / ephRad * 60

	r.Ho = (haVraieMin + r.DemiDiametre + r.Parallaxe) / 60

	if v.AvecPosition {
		r.AvecPosition = true
		r.LHA, r.Hc, r.Zn = HauteurAzimut(v.Lat, v.Lon, e)
		r.Intercept = (r.Ho - r.Hc) * 60
		if r.Intercept >= 0 {
			r.InterceptTexte = "vers"
		} else {
			r.InterceptTexte = "contre"
		}
		if math.Abs(r.Intercept) > 60 {
			r.Avertissements = append(r.Avertissements,
				"intercept supérieur à 60' : vérifier l'heure, la position estimée et le corps visé")
		}
	}
	return r, nil
}
