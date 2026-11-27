package private_types

import "math"

type TestCasesFromString struct {
	Name string
	Val  string
	Want float64
}

const (
	MIN2SEC = 60.0
	DEG2MIN = MIN2SEC
	DEG2SEC = DEG2MIN * MIN2SEC

	DEG2RAD       = math.Pi / 180.0
	RAD2DEG       = 180.0 / math.Pi
	ANGLE_EPSILON = 1e-3

	Noeud2kmh = 1.852

	EarthRadius          = 6371.0      // Rayon terrestre en km
	EarthRadiusKM        = EarthRadius // Rayon terrestre en km
	EarthRadiusNM        = 3440.065
	MilleNautiqueEnMetre = 1852.0
	KmEnMetre            = 1000.0
)

const (
	Nord Sens = "N"
	Sud  Sens = "S"
	Est  Sens = "E"
	West Sens = "W"
)
