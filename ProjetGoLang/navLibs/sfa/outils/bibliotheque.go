package outils

import (
	"math"

	navlib "navLib/sfa/navLibPkg"
)

func Distance(p1, p2 navlib.Position) (navlib.Distance, navlib.Cap) {

	// Conversion degrés vers radians
	lat1 := p1.Latitude().Deg()
	lon1 := p1.Longitude().Deg()
	lat2 := p2.Latitude().Deg()
	lon2 := p2.Longitude().Deg()

	// Différences de coordonnées
	dLat := lat2 - lat1
	dLon := lon2 - lon1

	// Formule de Haversine
	a := math.Pow(math.Sin(dLat/2), 2) +
		math.Cos(lat1)*math.Cos(lat2)*
			math.Pow(math.Sin(dLon/2), 2)

	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	return navlib.Distance(navlib.EarthRadius * c), 0
}
