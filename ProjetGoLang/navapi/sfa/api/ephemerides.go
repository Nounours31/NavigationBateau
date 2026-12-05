package api

// Éphémérides astronomiques pour la navigation : Soleil, Lune, 4 planètes
// (Vénus, Mars, Jupiter, Saturne), Polaris et les 57 étoiles de l'Almanach nautique,
// soit 64 corps.
//
// Pour chaque corps et une date UTC, Ephemerides() renvoie ce que donne un almanach :
// GHA, déclinaison, SHA, variation horaire de la déclinaison (d), demi-diamètre (SD),
// parallaxe horizontale (HP), équation du temps (Soleil), GHA du point vernal et ΔT.
//
// Modèles utilisés (positions apparentes géocentriques) :
//   - Soleil  : VSOP87 de la Terre tronquée (Meeus, annexe III), nutation et aberration ;
//     précision de l'ordre de la seconde d'arc ;
//   - Lune    : série de Meeus (chap. 47, 60 termes en longitude/distance et en latitude) ;
//   - Planètes: éléments képlériens de Standish (JPL, 1800-2050) avec temps de lumière ;
//     modèle approximatif pour Jupiter et Saturne, à surveiller par des références externes ;
//   - Étoiles : catalogue J2000 + mouvement propre, précession IAU 1976, nutation (4 termes)
//     et aberration annuelle.
//
// Tous les angles sont en degrés, sauf mention contraire.

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// TypeCorps distingue les familles de corps célestes.
type TypeCorps string

const (
	TypeSoleil  TypeCorps = "soleil"
	TypeLune    TypeCorps = "lune"
	TypePlanete TypeCorps = "planete"
	TypeEtoile  TypeCorps = "etoile"
)

// Corps décrit un corps céleste utilisable pour la navigation.
type Corps struct {
	ID          string    // identifiant stable (ex. "soleil", "sirius")
	Nom         string    // nom d'usage
	Type        TypeCorps // famille
	Designation string    // désignation de Bayer (ex. "α CMa") pour les étoiles
	Numero      int       // numéro de l'étoile dans l'Almanach nautique (1..57), 0 sinon
	Magnitude   float64   // magnitude visuelle (étoiles uniquement)

	// Catalogue (étoiles) : coordonnées ICRS à J2000, en degrés, et mouvement propre en mas/an
	// (pmRA contient déjà le facteur cos(δ)).
	ra, dec     float64
	pmRA, pmDec float64

	planete int // index dans ephPlanetes (Vénus..Saturne)
}

// Ephemeride est le résultat du calcul pour un corps à un instant donné.
type Ephemeride struct {
	Corps Corps
	UTC   time.Time

	DeltaT   float64 // ΔT = TT - UT, en secondes
	GHA      float64 // angle horaire à Greenwich, 0..360
	SHA      float64 // angle sidéral (360 - ascension droite), 0..360
	RA       float64 // ascension droite apparente, 0..360
	Dec      float64 // déclinaison apparente, -90..90
	GHAAries float64 // angle horaire de Greenwich du point vernal (apparent)

	D        float64 // variation de |déclinaison| sur l'heure qui suit, en minutes d'arc (convention de l'almanach)
	SD       float64 // demi-diamètre apparent, en minutes d'arc (0 pour les étoiles)
	HP       float64 // parallaxe horizontale, en minutes d'arc (0 pour les étoiles)
	EqT      float64 // équation du temps en secondes (Soleil uniquement, sinon 0)
	Distance float64 // distance en UA (Soleil, planètes) ou en km (Lune), 0 pour les étoiles
}

// LHA renvoie l'angle horaire local (longitude positive à l'est).
func (e Ephemeride) LHA(lonDeg float64) float64 { return ephNorm360(e.GHA + lonDeg) }

// LHAAries renvoie l'angle horaire local du point vernal.
func (e Ephemeride) LHAAries(lonDeg float64) float64 { return ephNorm360(e.GHAAries + lonDeg) }

// ---------------------------------------------------------------------------
// Catalogue des 64 corps
// ---------------------------------------------------------------------------

var ephPlanetes = []ephElements{
	// Vénus
	{0.72333566, 0.00000390, 0.00677672, -0.00004107, 3.39467605, -0.00078890,
		181.97909950, 58517.81538729, 131.60246718, 0.00268329, 76.67984255, -0.27769418},
	// Mars
	{1.52371034, 0.00001847, 0.09339410, 0.00007882, 1.84969142, -0.00813131,
		-4.55343205, 19140.30268499, -23.94362959, 0.44441088, 49.55953891, -0.29257343},
	// Jupiter
	{5.20288700, -0.00011607, 0.04838624, -0.00013253, 1.30439695, -0.00183714,
		34.39644051, 3034.74612775, 14.72847983, 0.21252668, 100.47390909, 0.20469106},
	// Saturne
	{9.53667594, -0.00125060, 0.05386179, -0.00050991, 2.48599187, 0.00193609,
		49.95424423, 1222.49362201, 92.59887831, -0.41897216, 113.66242448, -0.28867794},
}

// ephTerreMoyenne : barycentre Terre-Lune (Standish).
var ephTerreMoyenne = ephElements{1.00000261, 0.00000562, 0.01671123, -0.00004392, -0.00001531, -0.01294668,
	100.46457166, 35999.37306329, 102.93768193, 0.32327364, 0, 0}

// étoile construit une entrée du catalogue (coordonnées J2000 : ascension droite h m s,
// déclinaison signe d m s).
func etoile(num int, id, nom, bayer string, mag float64,
	rh, rm, rs float64, sgn float64, dd, dm, ds float64, pmRA, pmDec float64) Corps {
	return Corps{
		ID: id, Nom: nom, Type: TypeEtoile, Designation: bayer, Numero: num, Magnitude: mag,
		ra:   15 * (rh + rm/60 + rs/3600),
		dec:  sgn * (dd + dm/60 + ds/3600),
		pmRA: pmRA, pmDec: pmDec,
	}
}

// catalogue : Soleil, Lune, planètes, Polaris puis les 57 étoiles de l'Almanach nautique.
//
// Les coordonnées stellaires (ICRS, J2000, avec mouvement propre) proviennent de la mémoire
// du catalogue Hipparcos : elles sont à vérifier ou à remplacer par la table de référence
// (voir ephemerides_test.go pour les contrôles disponibles).
var catalogue = []Corps{
	{ID: "soleil", Nom: "Soleil", Type: TypeSoleil},
	{ID: "lune", Nom: "Lune", Type: TypeLune},
	{ID: "venus", Nom: "Vénus", Type: TypePlanete, planete: 0},
	{ID: "mars", Nom: "Mars", Type: TypePlanete, planete: 1},
	{ID: "jupiter", Nom: "Jupiter", Type: TypePlanete, planete: 2},
	{ID: "saturne", Nom: "Saturne", Type: TypePlanete, planete: 3},
	etoile(0, "polaris", "Polaris", "α UMi", 1.98, 2, 31, 49.09, 1, 89, 15, 50.8, 44.2, -11.7),

	etoile(1, "alpheratz", "Alpheratz", "α And", 2.06, 0, 8, 23.26, 1, 29, 5, 25.6, 136.0, -163.0),
	etoile(2, "ankaa", "Ankaa", "α Phe", 2.40, 0, 26, 17.05, -1, 42, 18, 21.5, 233.0, -354.0),
	etoile(3, "schedar", "Schedar", "α Cas", 2.23, 0, 40, 30.44, 1, 56, 32, 14.4, 50.4, -32.2),
	etoile(4, "diphda", "Diphda", "β Cet", 2.04, 0, 43, 35.37, -1, 17, 59, 11.8, 232.8, 32.7),
	etoile(5, "achernar", "Achernar", "α Eri", 0.46, 1, 37, 42.85, -1, 57, 14, 12.3, 88.0, -40.1),
	etoile(6, "hamal", "Hamal", "α Ari", 2.00, 2, 7, 10.41, 1, 23, 27, 44.7, 190.7, -145.8),
	etoile(7, "acamar", "Acamar", "θ¹ Eri", 3.20, 2, 58, 15.66, -1, 40, 18, 17.0, -53.5, 25.7),
	etoile(8, "menkar", "Menkar", "α Cet", 2.53, 3, 2, 16.77, 1, 4, 5, 23.1, -11.8, -78.8),
	etoile(9, "mirfak", "Mirfak", "α Per", 1.79, 3, 24, 19.37, 1, 49, 51, 40.2, 24.1, -26.0),
	etoile(10, "aldebaran", "Aldebaran", "α Tau", 0.85, 4, 35, 55.24, 1, 16, 30, 33.5, 62.8, -189.4),
	etoile(11, "rigel", "Rigel", "β Ori", 0.13, 5, 14, 32.27, -1, 8, 12, 5.9, 1.3, 0.5),
	etoile(12, "capella", "Capella", "α Aur", 0.08, 5, 16, 41.36, 1, 45, 59, 52.8, 75.5, -427.1),
	etoile(13, "bellatrix", "Bellatrix", "γ Ori", 1.64, 5, 25, 7.86, 1, 6, 20, 58.9, -8.8, -13.0),
	etoile(14, "elnath", "Elnath", "β Tau", 1.65, 5, 26, 17.51, 1, 28, 36, 26.8, 23.3, -174.2),
	etoile(15, "alnilam", "Alnilam", "ε Ori", 1.69, 5, 36, 12.81, -1, 1, 12, 6.9, 1.5, -1.2),
	etoile(16, "betelgeuse", "Betelgeuse", "α Ori", 0.50, 5, 55, 10.31, 1, 7, 24, 25.4, 27.5, 11.3),
	etoile(17, "canopus", "Canopus", "α Car", -0.72, 6, 23, 57.11, -1, 52, 41, 44.4, 19.9, 23.2),
	etoile(18, "sirius", "Sirius", "α CMa", -1.46, 6, 45, 8.92, -1, 16, 42, 58.0, -546.0, -1223.1),
	etoile(19, "adhara", "Adhara", "ε CMa", 1.50, 6, 58, 37.55, -1, 28, 58, 19.5, 2.6, 2.3),
	etoile(20, "procyon", "Procyon", "α CMi", 0.34, 7, 39, 18.12, 1, 5, 13, 29.9, -714.6, -1036.8),
	etoile(21, "pollux", "Pollux", "β Gem", 1.14, 7, 45, 18.95, 1, 28, 1, 34.3, -625.7, -45.9),
	etoile(22, "avior", "Avior", "ε Car", 1.86, 8, 22, 30.84, -1, 59, 30, 34.1, -25.0, 22.3),
	etoile(23, "suhail", "Suhail", "λ Vel", 2.21, 9, 7, 59.76, -1, 43, 25, 57.3, -23.2, 14.3),
	etoile(24, "miaplacidus", "Miaplacidus", "β Car", 1.67, 9, 13, 11.98, -1, 69, 43, 1.9, -157.7, 108.9),
	etoile(25, "alphard", "Alphard", "α Hya", 1.98, 9, 27, 35.24, -1, 8, 39, 30.9, -14.5, 33.3),
	etoile(26, "regulus", "Regulus", "α Leo", 1.35, 10, 8, 22.31, 1, 11, 58, 1.9, -249.4, 4.9),
	etoile(27, "dubhe", "Dubhe", "α UMa", 1.79, 11, 3, 43.67, 1, 61, 45, 3.7, -136.5, -35.3),
	etoile(28, "denebola", "Denebola", "β Leo", 2.14, 11, 49, 3.58, 1, 14, 34, 19.4, -499.0, -113.8),
	etoile(29, "gienah", "Gienah", "γ Crv", 2.59, 12, 15, 48.37, -1, 17, 32, 30.9, -159.5, 22.0),
	etoile(30, "acrux", "Acrux", "α Cru", 0.76, 12, 26, 35.90, -1, 63, 5, 56.7, -35.4, -14.9),
	etoile(31, "gacrux", "Gacrux", "γ Cru", 1.64, 12, 31, 9.96, -1, 57, 6, 47.6, 28.2, -264.6),
	etoile(32, "alioth", "Alioth", "ε UMa", 1.76, 12, 54, 1.74, 1, 55, 57, 35.4, 111.7, -8.7),
	etoile(33, "spica", "Spica", "α Vir", 0.97, 13, 25, 11.58, -1, 11, 9, 40.8, -42.4, -31.7),
	etoile(34, "alkaid", "Alkaid", "η UMa", 1.86, 13, 47, 32.44, 1, 49, 18, 47.8, -121.2, -15.6),
	etoile(35, "hadar", "Hadar", "β Cen", 0.61, 14, 3, 49.41, -1, 60, 22, 22.9, -33.0, -16.2),
	etoile(36, "menkent", "Menkent", "θ Cen", 2.06, 14, 6, 40.95, -1, 36, 22, 11.8, -519.3, -517.9),
	etoile(37, "arcturus", "Arcturus", "α Boo", -0.05, 14, 15, 39.67, 1, 19, 10, 56.7, -1093.4, -2000.1),
	etoile(38, "rigil-kentaurus", "Rigil Kentaurus", "α Cen", -0.01, 14, 39, 36.49, -1, 60, 50, 2.3, -3679.3, 473.7),
	etoile(39, "zubenelgenubi", "Zubenelgenubi", "α Lib", 2.75, 14, 50, 52.71, -1, 16, 2, 30.4, -105.7, -68.4),
	etoile(40, "kochab", "Kochab", "β UMi", 2.08, 14, 50, 41.18, 1, 74, 9, 19.8, -32.3, 11.9),
	etoile(41, "alphecca", "Alphecca", "α CrB", 2.22, 15, 34, 41.27, 1, 26, 42, 52.9, 120.4, -89.4),
	etoile(42, "antares", "Antares", "α Sco", 1.06, 16, 29, 24.46, -1, 26, 25, 55.2, -10.2, -23.2),
	etoile(43, "atria", "Atria", "α TrA", 1.92, 16, 48, 39.89, -1, 69, 1, 39.8, 17.9, -32.9),
	etoile(44, "sabik", "Sabik", "η Oph", 2.43, 17, 10, 22.69, -1, 15, 43, 29.7, 41.2, 98.9),
	etoile(45, "shaula", "Shaula", "λ Sco", 1.62, 17, 33, 36.52, -1, 37, 6, 13.8, -8.9, -29.9),
	etoile(46, "rasalhague", "Rasalhague", "α Oph", 2.08, 17, 34, 56.07, 1, 12, 33, 36.1, 110.1, -222.6),
	etoile(47, "eltanin", "Eltanin", "γ Dra", 2.23, 17, 56, 36.37, 1, 51, 29, 20.0, -8.5, -22.8),
	etoile(48, "kaus-australis", "Kaus Australis", "ε Sgr", 1.79, 18, 24, 10.32, -1, 34, 23, 4.6, -39.6, -124.1),
	etoile(49, "vega", "Vega", "α Lyr", 0.03, 18, 36, 56.34, 1, 38, 47, 1.3, 200.9, 286.2),
	etoile(50, "nunki", "Nunki", "σ Sgr", 2.05, 18, 55, 15.93, -1, 26, 17, 48.2, 13.9, -52.7),
	etoile(51, "altair", "Altair", "α Aql", 0.76, 19, 50, 47.00, 1, 8, 52, 6.0, 536.2, 385.3),
	etoile(52, "peacock", "Peacock", "α Pav", 1.94, 20, 25, 38.86, -1, 56, 44, 6.3, 7.7, -86.2),
	etoile(53, "deneb", "Deneb", "α Cyg", 1.25, 20, 41, 25.92, 1, 45, 16, 49.2, 2.0, 1.9),
	etoile(54, "enif", "Enif", "ε Peg", 2.39, 21, 44, 11.16, 1, 9, 52, 30.0, 30.0, 1.4),
	etoile(55, "alnair", "Al Na'ir", "α Gru", 1.74, 22, 8, 13.98, -1, 46, 57, 39.5, 127.6, -147.9),
	etoile(56, "fomalhaut", "Fomalhaut", "α PsA", 1.16, 22, 57, 39.05, -1, 29, 37, 20.1, 329.2, -164.7),
	etoile(57, "markab", "Markab", "α Peg", 2.49, 23, 4, 45.65, 1, 15, 12, 18.9, 61.1, -42.4),
}

// ListeCorps renvoie les 64 corps disponibles (copie).
func ListeCorps() []Corps {
	out := make([]Corps, len(catalogue))
	copy(out, catalogue)
	return out
}

// CorpsParID retrouve un corps par son identifiant (insensible à la casse).
func CorpsParID(id string) (Corps, bool) {
	id = strings.ToLower(strings.TrimSpace(id))
	for _, c := range catalogue {
		if c.ID == id {
			return c, true
		}
	}
	return Corps{}, false
}

// ---------------------------------------------------------------------------
// Utilitaires angulaires et temporels
// ---------------------------------------------------------------------------

const (
	ephRad           = math.Pi / 180
	ephJ2000         = 2451545.0
	ephUA            = 149597870.7 // km
	ephRayonTerre    = 6378.14     // km, rayon équatorial
	ephRayonLune     = 1737.4      // km
	ephMasseLuneInv  = 82.30057    // 1 + rapport des masses Terre/Lune
	ephAberration    = 20.49552    // constante d'aberration, secondes d'arc
	ephPremiereAnnee = 1900
	ephDerniereAnnee = 2100
)

func ephNorm360(x float64) float64 {
	x = math.Mod(x, 360)
	if x < 0 {
		x += 360
	}
	return x
}

func ephNorm180(x float64) float64 {
	x = ephNorm360(x)
	if x > 180 {
		x -= 360
	}
	return x
}

func ephSin(d float64) float64 { return math.Sin(d * ephRad) }
func ephCos(d float64) float64 { return math.Cos(d * ephRad) }
func ephTan(d float64) float64 { return math.Tan(d * ephRad) }

// ephTemps regroupe les échelles de temps d'un instant.
type ephTemps struct {
	utc    time.Time
	jdUT   float64 // jour julien UT (UTC assimilé à UT1)
	jdTT   float64 // jour julien TT
	t      float64 // siècles juliens TT depuis J2000
	deltaT float64 // secondes
}

func ephJourJulien(t time.Time) float64 {
	u := t.UTC()
	return float64(u.Unix())/86400 + float64(u.Nanosecond())/86400e9 + 2440587.5
}

// DeltaT renvoie ΔT = TT - UT (secondes) pour une année décimale (Espenak/Meeus,
// valeurs observées récentes ; au-delà de 2020 la valeur est maintenue à environ 69,3 s).
func DeltaT(annee float64) float64 {
	y := annee
	switch {
	case y < 1961:
		u := (y - 1820) / 100
		return -20 + 32*u*u
	case y < 1986:
		t := y - 1975
		return 45.45 + 1.067*t - t*t/260 - t*t*t/718
	case y < 2005:
		t := y - 2000
		return 63.86 + 0.3345*t - 0.060374*t*t + 0.0017275*t*t*t + 0.000651814*t*t*t*t + 0.00002373599*t*t*t*t*t
	case y < 2020:
		return 64.69 + (y-2005)*(69.36-64.69)/15
	case y < 2050:
		return 69.3
	default:
		u := (y - 1820) / 100
		return -20 + 32*u*u - 0.5628*(2150-y)
	}
}

func ephNouveauTemps(utc time.Time) (ephTemps, error) {
	u := utc.UTC()
	if u.Year() < ephPremiereAnnee || u.Year() > ephDerniereAnnee {
		return ephTemps{}, fmt.Errorf("date hors plage (%d à %d) : %s", ephPremiereAnnee, ephDerniereAnnee, u.Format(time.RFC3339))
	}
	annee := float64(u.Year()) + (float64(u.YearDay())-0.5)/365.25
	dt := DeltaT(annee)
	jdUT := ephJourJulien(u)
	jdTT := jdUT + dt/86400
	return ephTemps{utc: u, jdUT: jdUT, jdTT: jdTT, t: (jdTT - ephJ2000) / 36525, deltaT: dt}, nil
}

// ephObliquite renvoie l'obliquité moyenne de l'écliptique (degrés).
func ephObliquite(t float64) float64 {
	return 23.439291111 - 0.0130041667*t - 1.64e-7*t*t + 5.04e-7*t*t*t
}

// ephNutation renvoie la nutation en longitude et en obliquité (degrés), 4 termes (≈0,5").
func ephNutation(t float64) (dpsi, deps float64) {
	omega := 125.04452 - 1934.136261*t
	l := 280.4665 + 36000.7698*t
	lp := 218.3165 + 481267.8813*t
	dpsi = (-17.20*ephSin(omega) - 1.32*ephSin(2*l) - 0.23*ephSin(2*lp) + 0.21*ephSin(2*omega)) / 3600
	deps = (9.20*ephCos(omega) + 0.57*ephCos(2*l) + 0.10*ephCos(2*lp) - 0.09*ephCos(2*omega)) / 3600
	return dpsi, deps
}

// ephTempsSideral renvoie le temps sidéral apparent de Greenwich (degrés) = GHA du point vernal.
func ephTempsSideral(tm ephTemps, dpsi, epsVraie float64) float64 {
	d := tm.jdUT - ephJ2000
	tu := d / 36525
	gmst := 280.46061837 + 360.98564736629*d + 0.000387933*tu*tu - tu*tu*tu/38710000
	return ephNorm360(gmst + dpsi*ephCos(epsVraie))
}

func ephEclipticEquatorial(lon, lat, eps float64) (ra, dec float64) {
	ra = ephNorm360(math.Atan2(ephSin(lon)*ephCos(eps)-ephTan(lat)*ephSin(eps), ephCos(lon)) / ephRad)
	dec = math.Asin(ephSin(lat)*ephCos(eps)+ephCos(lat)*ephSin(eps)*ephSin(lon)) / ephRad
	return ra, dec
}

// ---------------------------------------------------------------------------
// Soleil
// ---------------------------------------------------------------------------

// Série VSOP87 (version D, équinoxe de la date) de la Terre, tronquée (Meeus, annexe III).
// Chaque terme est (A, B, C) : A·cos(B + C·τ) avec τ en millénaires juliens TT depuis J2000 ;
// A est en 1e-8 radian (L, B) ou 1e-8 UA (R).
var (
	vsopL = [][][3]float64{
		{
			{175347046, 0, 0}, {3341656, 4.6692568, 6283.0758500}, {34894, 4.62610, 12566.15170},
			{3497, 2.7441, 5753.3849}, {3418, 2.8289, 3.5231}, {3136, 3.6277, 77713.7715},
			{2676, 4.4181, 7860.4194}, {2343, 6.1352, 3930.2097}, {1324, 0.7425, 11506.7698},
			{1273, 2.0371, 529.6910}, {1199, 1.1096, 1577.3435}, {990, 5.233, 5884.927},
			{902, 2.045, 26.298}, {857, 3.508, 398.149}, {780, 1.179, 5223.694},
			{753, 2.533, 5507.553}, {505, 4.583, 18849.228}, {492, 4.205, 775.523},
			{357, 2.920, 0.067}, {317, 5.849, 11790.629}, {284, 1.899, 796.298},
			{271, 0.315, 10977.079}, {243, 0.345, 5486.778}, {206, 4.806, 2544.314},
			{205, 1.869, 5573.143}, {202, 2.458, 6069.777}, {156, 0.833, 213.299},
			{132, 3.411, 2942.463}, {126, 1.083, 20.775}, {115, 0.645, 0.980},
			{103, 0.636, 4694.003}, {102, 0.976, 15720.839}, {102, 4.267, 7.114},
			{99, 6.21, 2146.17}, {98, 0.68, 155.42}, {86, 5.98, 161000.69},
			{85, 1.30, 6275.96}, {85, 3.67, 71430.70}, {80, 1.81, 17260.15},
			{79, 3.04, 12036.46}, {75, 1.76, 5088.63}, {74, 3.50, 3154.69},
			{74, 4.68, 801.82}, {70, 0.83, 9437.76}, {62, 3.98, 8827.39},
			{61, 1.82, 7084.90}, {57, 2.78, 6286.60}, {56, 4.39, 14143.50},
			{56, 3.47, 6279.55}, {52, 0.19, 12139.55}, {52, 1.33, 1748.02},
			{51, 0.28, 5856.48}, {49, 0.49, 1194.45}, {41, 5.37, 8429.24},
			{41, 2.40, 19651.05}, {39, 6.17, 10447.39}, {37, 6.04, 10213.29},
			{37, 2.57, 1059.38}, {36, 1.71, 2352.87}, {36, 1.78, 6812.77},
			{33, 0.59, 17789.85}, {30, 0.44, 83996.85}, {30, 2.74, 1349.87},
			{25, 3.16, 4690.48},
		},
		{
			{628331966747, 0, 0}, {206059, 2.678235, 6283.075850}, {4303, 2.6351, 12566.1517},
			{425, 1.590, 3.523}, {119, 5.796, 26.298}, {109, 2.966, 1577.344},
			{93, 2.59, 18849.23}, {72, 1.14, 529.69}, {68, 1.87, 398.15},
			{67, 4.41, 5507.55}, {59, 2.89, 5223.69}, {56, 2.17, 155.42},
			{45, 0.40, 796.30}, {36, 0.47, 775.52}, {29, 2.65, 7.11},
			{21, 5.34, 0.98}, {19, 1.85, 5486.78}, {19, 4.97, 213.30},
			{17, 2.99, 6275.96}, {16, 0.03, 2544.31}, {16, 1.43, 2146.17},
			{15, 1.21, 10977.08}, {12, 2.83, 1748.02}, {12, 3.26, 5088.63},
			{12, 5.27, 1194.45}, {12, 2.08, 4694.00}, {11, 0.77, 553.57},
			{10, 1.30, 6286.60}, {10, 4.24, 1349.87}, {9, 2.70, 242.73},
			{9, 5.64, 951.72}, {8, 5.30, 2352.87}, {6, 2.65, 9437.76},
			{6, 4.67, 4690.48},
		},
		{
			{52919, 0, 0}, {8720, 1.0721, 6283.0758}, {309, 0.867, 12566.152},
			{27, 0.05, 3.52}, {16, 5.19, 26.30}, {16, 3.68, 155.42},
			{10, 0.76, 18849.23}, {9, 2.06, 77713.77}, {7, 0.83, 775.52},
			{5, 4.66, 1577.34}, {4, 1.03, 7.11}, {4, 3.44, 5573.14},
			{3, 5.14, 796.30}, {3, 6.05, 5507.55}, {3, 1.19, 242.73},
			{3, 6.12, 529.69}, {3, 0.31, 398.15}, {3, 2.28, 553.57},
			{2, 4.38, 5223.69}, {2, 3.75, 0.98},
		},
		{
			{289, 5.844, 6283.076}, {35, 0, 0}, {17, 5.49, 12566.15},
			{3, 5.20, 155.42}, {1, 4.72, 3.52}, {1, 5.30, 18849.23}, {1, 5.97, 242.73},
		},
		{
			{114, 3.142, 0}, {8, 4.13, 6283.08}, {1, 3.84, 12566.15},
		},
		{
			{1, 3.14, 0},
		},
	}
	vsopB = [][][3]float64{
		{
			{280, 3.199, 84334.662}, {102, 5.422, 5507.553}, {80, 3.88, 5223.69},
			{44, 3.70, 2352.87}, {32, 4.00, 1577.34},
		},
		{
			{9, 3.90, 5507.55}, {6, 1.73, 5223.69},
		},
	}
	vsopR = [][][3]float64{
		{
			{100013989, 0, 0}, {1670700, 3.0984635, 6283.0758500}, {13956, 3.05525, 12566.15170},
			{3084, 5.1985, 77713.7715}, {1628, 1.1739, 5753.3849}, {1576, 2.8469, 7860.4194},
			{925, 5.453, 11506.770}, {542, 4.564, 3930.210}, {472, 3.661, 5884.927},
			{346, 0.964, 5507.553}, {329, 5.900, 5223.694}, {307, 0.299, 5573.143},
			{243, 4.273, 11790.629}, {212, 5.847, 1577.344}, {186, 5.022, 10977.079},
			{175, 3.012, 18849.228}, {110, 5.055, 5486.778}, {98, 0.89, 6069.78},
			{86, 5.69, 15720.84}, {86, 1.27, 161000.69}, {65, 0.27, 17260.15},
			{63, 0.92, 529.69}, {57, 2.01, 83996.85}, {56, 5.24, 71430.70},
			{49, 3.25, 2544.31}, {47, 2.58, 775.52}, {45, 5.54, 9437.76},
			{43, 6.01, 6275.96}, {39, 5.36, 4694.00}, {38, 2.39, 8827.39},
			{37, 0.83, 19651.05}, {37, 4.90, 12139.55}, {36, 1.67, 12036.46},
			{35, 1.84, 2942.46}, {33, 0.24, 7084.90}, {32, 0.18, 5088.63},
			{32, 1.78, 398.15}, {28, 1.21, 6286.60}, {28, 1.90, 6279.55},
			{26, 4.59, 10447.39},
		},
		{
			{103019, 1.107490, 6283.075850}, {1721, 1.0644, 12566.1517}, {702, 3.142, 0},
			{32, 1.02, 18849.23}, {31, 2.84, 5507.55}, {25, 1.32, 5223.69},
			{18, 1.42, 1577.34}, {10, 5.91, 10977.08}, {9, 1.42, 6275.96}, {9, 0.27, 5486.78},
		},
		{
			{4359, 5.7846, 6283.0758}, {124, 5.579, 12566.152}, {12, 3.14, 0},
			{9, 3.63, 77713.77}, {6, 1.87, 5573.14}, {3, 5.47, 18849.23},
		},
		{
			{145, 4.273, 6283.076}, {7, 3.92, 12566.15},
		},
		{
			{4, 2.56, 6283.08},
		},
	}
)

// ephVSOP évalue une série VSOP87 (somme sur les puissances de τ) ; résultat en radians ou UA.
func ephVSOP(serie [][][3]float64, tau float64) float64 {
	total := 0.0
	puissance := 1.0
	for _, groupe := range serie {
		somme := 0.0
		for _, terme := range groupe {
			somme += terme[0] * math.Cos(terme[1]+terme[2]*tau)
		}
		total += somme * puissance
		puissance *= tau
	}
	return total / 1e8
}

// ephSoleil renvoie la longitude écliptique vraie du Soleil (géométrique, équinoxe moyen de la
// date, repère FK5) en degrés et la distance Terre-Soleil en UA, à partir de VSOP87.
func ephSoleil(t float64) (lon, rayon float64) {
	tau := t / 10
	l := ephVSOP(vsopL, tau) / ephRad // longitude héliocentrique de la Terre
	rayon = ephVSOP(vsopR, tau)
	lon = ephNorm360(l + 180 - 0.09033/3600) // correction FK5
	return lon, rayon
}

// ephSoleilLatitude renvoie la latitude écliptique géocentrique du Soleil (degrés, ≤ 1,2").
func ephSoleilLatitude(t float64) float64 {
	return -ephVSOP(vsopB, t/10) / ephRad
}

// ---------------------------------------------------------------------------
// Lune (Meeus, chapitre 47)
// ---------------------------------------------------------------------------

type ephTermeLune struct {
	d, m, mp, f int
	coef        float64 // Σl (1e-6 degré) ou Σb ; en Σr : 1e-3 km
	r           float64 // Σr (1e-3 km), tableau longitude seulement
}

var ephLuneLR = []ephTermeLune{
	{0, 0, 1, 0, 6288774, -20905355}, {2, 0, -1, 0, 1274027, -3699111}, {2, 0, 0, 0, 658314, -2955968},
	{0, 0, 2, 0, 213618, -569925}, {0, 1, 0, 0, -185116, 48888}, {0, 0, 0, 2, -114332, -3149},
	{2, 0, -2, 0, 58793, 246158}, {2, -1, -1, 0, 57066, -152138}, {2, 0, 1, 0, 53322, -170733},
	{2, -1, 0, 0, 45758, -204586}, {0, 1, -1, 0, -40923, -129620}, {1, 0, 0, 0, -34720, 108743},
	{0, 1, 1, 0, -30383, 104755}, {2, 0, 0, -2, 15327, 10321}, {0, 0, 1, 2, -12528, 0},
	{0, 0, 1, -2, 10980, 79661}, {4, 0, -1, 0, 10675, -34782}, {0, 0, 3, 0, 10034, -23210},
	{4, 0, -2, 0, 8548, -21636}, {2, 1, -1, 0, -7888, 24208}, {2, 1, 0, 0, -6766, 30824},
	{1, 0, -1, 0, -5163, -8379}, {1, 1, 0, 0, 4987, -16675}, {2, -1, 1, 0, 4036, -12831},
	{2, 0, 2, 0, 3994, -10445}, {4, 0, 0, 0, 3861, -11650}, {2, 0, -3, 0, 3665, 14403},
	{0, 1, -2, 0, -2689, -7003}, {2, 0, -1, 2, -2602, 0}, {2, -1, -2, 0, 2390, 10056},
	{1, 0, 1, 0, -2348, 6322}, {2, -2, 0, 0, 2236, -9884}, {0, 1, 2, 0, -2120, 5751},
	{0, 2, 0, 0, -2069, 0}, {2, -2, -1, 0, 2048, -4950}, {2, 0, 1, -2, -1773, 4130},
	{2, 0, 0, 2, -1595, 0}, {4, -1, -1, 0, 1215, -3958}, {0, 0, 2, 2, -1110, 0},
	{3, 0, -1, 0, -892, 3258}, {2, 1, 1, 0, -810, 2616}, {4, -1, -2, 0, 759, -1897},
	{0, 2, -1, 0, -713, -2117}, {2, 2, -1, 0, -700, 2354}, {2, 1, -2, 0, 691, 0},
	{2, -1, 0, -2, 596, 0}, {4, 0, 1, 0, 549, -1423}, {0, 0, 4, 0, 537, -1117},
	{4, -1, 0, 0, 520, -1571}, {1, 0, -2, 0, -487, -1739}, {2, 1, 0, -2, -399, 0},
	{0, 0, 2, -2, -381, -4421}, {1, 1, 1, 0, 351, 0}, {3, 0, -2, 0, -340, 0},
	{4, 0, -3, 0, 330, 0}, {2, -1, 2, 0, 327, 0}, {0, 2, 1, 0, -323, 1165},
	{1, 1, -1, 0, 299, 0}, {2, 0, 3, 0, 294, 0}, {2, 0, -1, -2, 0, 8752},
}

var ephLuneB = []ephTermeLune{
	{0, 0, 0, 1, 5128122, 0}, {0, 0, 1, 1, 280602, 0}, {0, 0, 1, -1, 277693, 0},
	{2, 0, 0, -1, 173237, 0}, {2, 0, -1, 1, 55413, 0}, {2, 0, -1, -1, 46271, 0},
	{2, 0, 0, 1, 32573, 0}, {0, 0, 2, 1, 17198, 0}, {2, 0, 1, -1, 9266, 0},
	{0, 0, 2, -1, 8822, 0}, {2, -1, 0, -1, 8216, 0}, {2, 0, -2, -1, 4324, 0},
	{2, 0, 1, 1, 4200, 0}, {2, 1, 0, -1, -3359, 0}, {2, -1, -1, 1, 2463, 0},
	{2, -1, 0, 1, 2211, 0}, {2, -1, -1, -1, 2065, 0}, {0, 1, -1, -1, -1870, 0},
	{4, 0, -1, -1, 1828, 0}, {0, 1, 0, 1, -1794, 0}, {0, 0, 0, 3, -1749, 0},
	{0, 1, -1, 1, -1565, 0}, {1, 0, 0, 1, -1491, 0}, {0, 1, 1, 1, -1475, 0},
	{0, 1, 1, -1, -1410, 0}, {0, 1, 0, -1, -1344, 0}, {1, 0, 0, -1, -1335, 0},
	{0, 0, 3, 1, 1107, 0}, {4, 0, 0, -1, 1021, 0}, {4, 0, -1, 1, 833, 0},
	{0, 0, 1, -3, 777, 0}, {4, 0, -2, 1, 671, 0}, {2, 0, 0, -3, 607, 0},
	{2, 0, 2, -1, 596, 0}, {2, -1, 1, -1, 491, 0}, {2, 0, -2, 1, -451, 0},
	{0, 0, 3, -1, 439, 0}, {2, 0, 2, 1, 422, 0}, {2, 0, -3, -1, 421, 0},
	{2, 1, -1, 1, -366, 0}, {2, 1, 0, 1, -351, 0}, {4, 0, 0, 1, 331, 0},
	{2, -1, 1, 1, 315, 0}, {2, -2, 0, -1, 302, 0}, {0, 0, 1, 3, -283, 0},
	{2, 1, 1, -1, -229, 0}, {1, 1, 0, -1, 223, 0}, {1, 1, 0, 1, 223, 0},
	{0, 1, -2, -1, -220, 0}, {2, 1, -1, -1, -220, 0}, {1, 0, 1, 1, -185, 0},
	{2, -1, -2, -1, 181, 0}, {0, 1, 2, 1, -177, 0}, {4, 0, -2, -1, 176, 0},
	{4, -1, -1, -1, 166, 0}, {1, 0, -1, -1, -164, 0}, {4, 0, 1, -1, 132, 0},
	{1, 0, -1, 1, -119, 0}, {4, -1, 0, -1, 115, 0}, {2, -2, 0, 1, 107, 0},
}

// ephLune renvoie la longitude et la latitude géocentriques (équinoxe moyen de la date,
// sans nutation) en degrés, et la distance au centre de la Terre en km.
func ephLune(t float64) (lon, lat, dist float64) {
	lp := ephNorm360(218.3164477 + 481267.88123421*t - 0.0015786*t*t + t*t*t/538841 - t*t*t*t/65194000)
	d := ephNorm360(297.8501921 + 445267.1114034*t - 0.0018819*t*t + t*t*t/545868 - t*t*t*t/113065000)
	m := ephNorm360(357.5291092 + 35999.0502909*t - 0.0001536*t*t + t*t*t/24490000)
	mp := ephNorm360(134.9633964 + 477198.8675055*t + 0.0087414*t*t + t*t*t/69699 - t*t*t*t/14712000)
	f := ephNorm360(93.2720950 + 483202.0175233*t - 0.0036539*t*t - t*t*t/3526000 + t*t*t*t/863310000)
	a1 := ephNorm360(119.75 + 131.849*t)
	a2 := ephNorm360(53.09 + 479264.290*t)
	a3 := ephNorm360(313.45 + 481266.484*t)
	e := 1 - 0.002516*t - 0.0000074*t*t

	facteurE := func(m int) float64 {
		switch m {
		case 1, -1:
			return e
		case 2, -2:
			return e * e
		}
		return 1
	}

	var sl, sr, sb float64
	for _, k := range ephLuneLR {
		arg := float64(k.d)*d + float64(k.m)*m + float64(k.mp)*mp + float64(k.f)*f
		fe := facteurE(k.m)
		sl += k.coef * fe * ephSin(arg)
		sr += k.r * fe * ephCos(arg)
	}
	for _, k := range ephLuneB {
		arg := float64(k.d)*d + float64(k.m)*m + float64(k.mp)*mp + float64(k.f)*f
		sb += k.coef * facteurE(k.m) * ephSin(arg)
	}
	sl += 3958*ephSin(a1) + 1962*ephSin(lp-f) + 318*ephSin(a2)
	sb += -2235*ephSin(lp) + 382*ephSin(a3) + 175*ephSin(a1-f) + 175*ephSin(a1+f) + 127*ephSin(lp-mp) - 115*ephSin(lp+mp)

	lon = ephNorm360(lp + sl/1e6)
	lat = sb / 1e6
	dist = 385000.56 + sr/1000
	return lon, lat, dist
}

// ---------------------------------------------------------------------------
// Planètes (éléments képlériens de Standish, validité 1800-2050)
// ---------------------------------------------------------------------------

// ephElements : a (UA), e, I, L, ϖ, Ω (degrés) et leurs variations par siècle julien.
type ephElements struct {
	a, da, e, de, i, di, l, dl, w, dw, omg, domg float64
}

// ephKepler résout l'équation de Kepler (M en degrés) et renvoie l'anomalie excentrique en radians.
func ephKepler(mDeg, e float64) float64 {
	m := mDeg * ephRad
	ex := m + e*math.Sin(m)
	for i := 0; i < 50; i++ {
		dE := (m - (ex - e*math.Sin(ex))) / (1 - e*math.Cos(ex))
		ex += dE
		if math.Abs(dE) < 1e-12 {
			break
		}
	}
	return ex
}

// ephHeliocentrique renvoie la position héliocentrique (UA), repère écliptique J2000.
func ephHeliocentrique(el ephElements, t float64) [3]float64 {
	a := el.a + el.da*t
	e := el.e + el.de*t
	inc := el.i + el.di*t
	l := el.l + el.dl*t
	w := el.w + el.dw*t
	om := el.omg + el.domg*t
	arg := w - om
	ex := ephKepler(ephNorm180(l-w), e)

	xp := a * (math.Cos(ex) - e)
	yp := a * math.Sqrt(1-e*e) * math.Sin(ex)

	cw, sw := ephCos(arg), ephSin(arg)
	co, so := ephCos(om), ephSin(om)
	ci, si := ephCos(inc), ephSin(inc)
	return [3]float64{
		(cw*co-sw*so*ci)*xp + (-sw*co-cw*so*ci)*yp,
		(cw*so+sw*co*ci)*xp + (-sw*so+cw*co*ci)*yp,
		(sw*si)*xp + (cw*si)*yp,
	}
}

// ephTerre renvoie la position héliocentrique de la Terre (centre de la Terre, et non du
// barycentre Terre-Lune), écliptique J2000, en UA.
func ephTerre(t float64) [3]float64 {
	emb := ephHeliocentrique(ephTerreMoyenne, t)
	lon, lat, dist := ephLune(t)
	lon -= (5029.0966*t + 1.11113*t*t) / 3600 // retour à l'équinoxe J2000
	r := dist / ephUA / ephMasseLuneInv
	return [3]float64{
		emb[0] - r*ephCos(lat)*ephCos(lon),
		emb[1] - r*ephCos(lat)*ephSin(lon),
		emb[2] - r*ephSin(lat),
	}
}

// ephPlanete renvoie l'ascension droite et la déclinaison astrométriques J2000 (corrigées
// du temps de lumière) et la distance géocentrique en UA.
func ephPlanete(idx int, t float64) (ra, dec, dist float64) {
	terre := ephTerre(t)
	tau := 0.0 // temps de lumière en jours
	var g [3]float64
	for k := 0; k < 3; k++ {
		p := ephHeliocentrique(ephPlanetes[idx], t-tau/36525)
		g = [3]float64{p[0] - terre[0], p[1] - terre[1], p[2] - terre[2]}
		dist = math.Sqrt(g[0]*g[0] + g[1]*g[1] + g[2]*g[2])
		tau = dist * 0.0057755183
	}
	eps := 23.4392911
	x := g[0]
	y := g[1]*ephCos(eps) - g[2]*ephSin(eps)
	z := g[1]*ephSin(eps) + g[2]*ephCos(eps)
	ra = ephNorm360(math.Atan2(y, x) / ephRad)
	dec = math.Asin(z/dist) / ephRad
	return ra, dec, dist
}

// ephRayonPlanete : rayon équatorial en km (pour le demi-diamètre apparent).
var ephRayonPlanete = []float64{6051.8, 3396.2, 71492, 60268}

// ---------------------------------------------------------------------------
// Place apparente d'un point J2000 (étoiles, planètes)
// ---------------------------------------------------------------------------

// ephApparent passe d'une position astrométrique J2000 à la position apparente de la date :
// précession IAU 1976, nutation, aberration annuelle.
func ephApparent(ra0, dec0, t, dpsi, deps, epsVraie, lonSoleil float64) (ra, dec float64) {
	// Précession.
	zeta := (2306.2181*t + 0.30188*t*t + 0.017998*t*t*t) / 3600
	z := (2306.2181*t + 1.09468*t*t + 0.018203*t*t*t) / 3600
	theta := (2004.3109*t - 0.42665*t*t - 0.041833*t*t*t) / 3600
	a := ephCos(dec0) * ephSin(ra0+zeta)
	b := ephCos(theta)*ephCos(dec0)*ephCos(ra0+zeta) - ephSin(theta)*ephSin(dec0)
	c := ephSin(theta)*ephCos(dec0)*ephCos(ra0+zeta) + ephCos(theta)*ephSin(dec0)
	ra = ephNorm360(math.Atan2(a, b)/ephRad + z)
	dec = math.Asin(c) / ephRad

	// Nutation.
	epsM := epsVraie - deps
	dRA := (ephCos(epsM)+ephSin(epsM)*ephSin(ra)*ephTan(dec))*dpsi - (ephCos(ra)*ephTan(dec))*deps
	dDec := ephSin(epsM)*ephCos(ra)*dpsi + ephSin(ra)*deps
	ra += dRA
	dec += dDec

	// Aberration annuelle.
	k := ephAberration / 3600
	dRA = -k * (ephCos(ra)*ephCos(lonSoleil)*ephCos(epsVraie) + ephSin(ra)*ephSin(lonSoleil)) / ephCos(dec)
	dDec = -k * (ephCos(lonSoleil)*ephCos(epsVraie)*(ephTan(epsVraie)*ephCos(dec)-ephSin(ra)*ephSin(dec)) +
		ephCos(ra)*ephSin(dec)*ephSin(lonSoleil))
	ra += dRA
	dec += dDec
	return ephNorm360(ra), dec
}

// ---------------------------------------------------------------------------
// Calcul d'une éphéméride
// ---------------------------------------------------------------------------

// ephPosition : place apparente d'un corps à un instant (sans GHA).
type ephPosition struct {
	ra, dec  float64
	sd, hp   float64 // minutes d'arc
	distance float64
	gast     float64
}

func ephCalculer(c Corps, tm ephTemps) ephPosition {
	t := tm.t
	dpsi, deps := ephNutation(t)
	epsVraie := ephObliquite(t) + deps
	lonSoleil, rayonSoleil := ephSoleil(t)
	p := ephPosition{gast: ephTempsSideral(tm, dpsi, epsVraie)}

	switch c.Type {
	case TypeSoleil:
		lonApp := lonSoleil + dpsi - ephAberration/3600/rayonSoleil
		p.ra, p.dec = ephEclipticEquatorial(lonApp, ephSoleilLatitude(t), epsVraie)
		p.sd = 959.63 / rayonSoleil / 60
		p.hp = 8.794 / rayonSoleil / 60
		p.distance = rayonSoleil

	case TypeLune:
		lon, lat, dist := ephLune(t)
		p.ra, p.dec = ephEclipticEquatorial(lon+dpsi, lat, epsVraie)
		p.hp = math.Asin(ephRayonTerre/dist) / ephRad * 60
		p.sd = math.Asin(ephRayonLune/dist) / ephRad * 60
		p.distance = dist

	case TypePlanete:
		ra0, dec0, dist := ephPlanete(c.planete, t)
		p.ra, p.dec = ephApparent(ra0, dec0, t, dpsi, deps, epsVraie, lonSoleil)
		p.sd = math.Asin(ephRayonPlanete[c.planete]/(dist*ephUA)) / ephRad * 60
		p.hp = 8.794 / dist / 60
		p.distance = dist

	default: // étoile : mouvement propre depuis J2000 puis place apparente
		dt := t * 100 // années
		ra0 := c.ra + c.pmRA*dt/3.6e6/ephCos(c.dec)
		dec0 := c.dec + c.pmDec*dt/3.6e6
		p.ra, p.dec = ephApparent(ra0, dec0, t, dpsi, deps, epsVraie, lonSoleil)
	}
	return p
}

// Ephemerides calcule l'éphéméride d'un corps pour un instant UTC.
func Ephemerides(c Corps, utc time.Time) (Ephemeride, error) {
	tm, err := ephNouveauTemps(utc)
	if err != nil {
		return Ephemeride{}, err
	}
	p := ephCalculer(c, tm)

	// Variation de la déclinaison sur l'heure suivante (colonne « d » de l'almanach).
	tm1, err := ephNouveauTemps(tm.utc.Add(time.Hour))
	if err != nil {
		tm1 = tm
	}
	p1 := ephCalculer(c, tm1)

	// Convention de l'almanach : d est positif quand la déclinaison s'éloigne de l'équateur
	// (hémisphère Nord ou Sud), négatif quand elle s'en rapproche.
	signeDec := 1.0
	if p.dec < 0 {
		signeDec = -1
	}

	e := Ephemeride{
		Corps:    c,
		UTC:      tm.utc,
		DeltaT:   tm.deltaT,
		RA:       p.ra,
		Dec:      p.dec,
		GHA:      ephNorm360(p.gast - p.ra),
		SHA:      ephNorm360(-p.ra),
		GHAAries: p.gast,
		D:        (p1.dec - p.dec) * 60 * signeDec,
		SD:       p.sd,
		HP:       p.hp,
		Distance: p.distance,
	}
	if c.Type == TypeSoleil {
		heures := float64(tm.utc.Hour()) + float64(tm.utc.Minute())/60 + (float64(tm.utc.Second())+float64(tm.utc.Nanosecond())/1e9)/3600
		soleilMoyen := ephNorm360(15*heures + 180)
		e.EqT = ephNorm180(e.GHA-soleilMoyen) * 240 // 1° = 4 min = 240 s
	}
	return e, nil
}
