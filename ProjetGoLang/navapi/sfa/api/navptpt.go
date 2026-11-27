package api

import (
	"math"
	"navapi/internal/private_types"
	"navapi/sfa/types"
	"time"
)

// CalculateNavigation calcule l'orthodromie, la loxodromie, le vertex et 3 points intermédiaires.
func CalculateNavigation(p1, p2 types.Position) NavResult {
	lat1 := p1.Latitude().Rad()
	lon1 := p1.Longitude().Rad()
	lat2 := p2.Latitude().Rad()
	lon2 := p2.Longitude().Rad()

	dLat := lat2 - lat1
	dLon := wrapLonRad(lon2 - lon1)

	// --- 1. ORTHODROMIE ---
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	sigma := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	orthoDistNM := sigma * private_types.EarthRadiusNM

	y := math.Sin(dLon) * math.Cos(lat2)
	x := math.Cos(lat1)*math.Sin(lat2) - math.Sin(lat1)*math.Cos(lat2)*math.Cos(dLon)
	orthoInitCap := normalizeDeg(math.Atan2(y, x) / private_types.DEG2RAD)

	yRev := math.Sin(-dLon) * math.Cos(lat1)
	xRev := math.Cos(lat2)*math.Sin(lat1) - math.Sin(lat2)*math.Cos(lat1)*math.Cos(-dLon)
	orthoFinalCap := normalizeDeg((math.Atan2(yRev, xRev) / private_types.DEG2RAD) + 180.0)

	// --- 2. VERTEX ---
	capInitRad := orthoInitCap * private_types.DEG2RAD
	cosLatV := math.Cos(lat1) * math.Abs(math.Sin(capInitRad))
	if cosLatV > 1.0 {
		cosLatV = 1.0
	}
	latV := math.Acos(cosLatV)
	if orthoInitCap > 90 && orthoInitCap < 270 {
		latV = -latV
	} else if (orthoInitCap == 90 || orthoInitCap == 270) && lat1 < 0 {
		latV = -latV
	}

	var lonV float64
	if math.Abs(math.Sin(capInitRad)) < 1e-12 {
		lonV = lon1
	} else {
		dLonV := math.Atan2(1.0, math.Sin(lat1)*math.Tan(capInitRad))
		lonV = wrapLonRad(lon1 + dLonV)
	}

	// --- 3. POINTS INTERMÉDIAIRES (Slerp) ---
	waypoints := IntermediatePoints(p1, p2, 3)

	// --- 4. LOXODROMIE ---
	dPsi := math.Log(math.Tan(math.Pi/4+lat2/2) / math.Tan(math.Pi/4+lat1/2))
	var q float64
	if math.Abs(dPsi) > 1e-12 {
		q = dLat / dPsi
	} else {
		q = math.Cos(lat1)
	}

	loxoCap := normalizeDeg(math.Atan2(dLon, dPsi) / private_types.DEG2RAD)
	loxoAngle := math.Hypot(dLat, q*dLon)
	loxoDistNM := loxoAngle * private_types.EarthRadiusNM

	latPt := types.NewLatitude()
	latPt.SetDeg(latV / private_types.DEG2RAD)

	lonPt := types.NewLongitude()
	lonPt.SetDeg(wrapLonRad(lonV) / private_types.DEG2RAD)

	ortho := orthoResult{
		orthoDistance:   *types.NewDistance().SetAsMn(orthoDistNM),
		orthoInitialCap: *types.NewCap().SetDeg(orthoInitCap),
		orthoFinalCap:   *types.NewCap().SetDeg(orthoFinalCap),
		vertex:          *types.NewPosition(latPt, lonPt),
		waypoints:       waypoints,
	}
	loxo := loxoResult{
		loxoDistance: *types.NewDistance().SetAsMn(loxoDistNM),
		loxoCap:      *types.NewCap().SetDeg(loxoCap),
	}

	return NavResult{
		ortho: ortho,
		loxo:  loxo,
	}
}

// IntermediatePoints génère n points régulièrement espacés le long de l'arc orthodromique.
func IntermediatePoints(p1, p2 types.Position, count int) []types.Position {
	if count <= 0 {
		return nil
	}

	lat1 := p1.Latitude().Rad()
	lon1 := p1.Longitude().Rad()
	lat2 := p2.Latitude().Rad()
	lon2 := p2.Longitude().Rad()

	dLat := lat2 - lat1
	dLon := wrapLonRad(lon2 - lon1)

	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1)*math.Cos(lat2)*math.Sin(dLon/2)*math.Sin(dLon/2)
	sigma := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))

	points := make([]types.Position, count)
	// Si les deux points sont confondus, on renvoie le point de départ
	if sigma < 1e-12 {
		for i := 0; i < count; i++ {
			points[i] = p1
		}
		return points
	}

	sinSigma := math.Sin(sigma)
	for i := 1; i <= count; i++ {
		f := float64(i) / float64(count+1) // Fractions : 1/4, 2/4, 3/4 pour count = 3
		A := math.Sin((1-f)*sigma) / sinSigma
		B := math.Sin(f*sigma) / sinSigma

		x := A*math.Cos(lat1)*math.Cos(lon1) + B*math.Cos(lat2)*math.Cos(lon2)
		y := A*math.Cos(lat1)*math.Sin(lon1) + B*math.Cos(lat2)*math.Sin(lon2)
		z := A*math.Sin(lat1) + B*math.Sin(lat2)

		latI := math.Atan2(z, math.Hypot(x, y))
		lonI := math.Atan2(y, x)

		latPt := types.NewLatitude()
		latPt.SetDeg(latI / private_types.DEG2RAD)

		lonPt := types.NewLongitude()
		lonPt.SetDeg(wrapLonRad(lonI) / private_types.DEG2RAD)

		points[i-1] = *types.NewPosition(latPt, lonPt)
	}

	return points
}

// NavigateFrom calcule la position atteinte en partant de start et en suivant
// le cap indiqué (route loxodromique, cap constant) à la vitesse donnée pendant duration.
func NavigateFrom(start types.Position, cap types.Cap, speed types.Vitesse, duration time.Duration) types.Position {
	return Destination(start, cap, speed.DistanceOver(duration))
}

// Destination calcule la position atteinte en partant de start et en parcourant
// distance en suivant un cap constant (loxodromie). Le cap est en degrés,
// 0 = nord, 90 = est. Une distance négative fait reculer sur la même route.
//
// Si la route franchit un pôle, la latitude est repliée de l'autre côté et la
// longitude est décalée de 180° (exact pour un cap nord/sud, approximatif sinon).
func Destination(start types.Position, cap types.Cap, distance types.Distance) types.Position {
	lat1 := start.Latitude().Rad()
	lon1 := start.Longitude().Rad()

	delta := distance.Mn() / private_types.EarthRadiusNM // distance angulaire en radians
	capRad := cap.Rad()

	dLat := delta * math.Cos(capRad)
	lat2 := lat1 + dLat
	lonShift := 0.0
	if math.Abs(lat2) > math.Pi/2 {
		// Franchissement d'un pôle : on replie la latitude
		if lat2 > 0 {
			lat2 = math.Pi - lat2
		} else {
			lat2 = -math.Pi - lat2
		}
		lonShift = math.Pi
	}

	dPsi := math.Log(math.Tan(math.Pi/4+lat2/2) / math.Tan(math.Pi/4+lat1/2))
	var q float64
	if math.Abs(dPsi) > 1e-12 {
		q = dLat / dPsi
	} else {
		q = math.Cos(lat1)
	}

	dLon := 0.0
	if math.Abs(q) > 1e-12 { // au pôle exact, la longitude n'a plus de sens
		dLon = delta * math.Sin(capRad) / q
	}
	lon2 := wrapLonRad(lon1 + dLon + lonShift)

	latPt := types.NewLatitude()
	latPt.SetDeg(lat2 / private_types.DEG2RAD)

	lonPt := types.NewLongitude()
	lonPt.SetDeg(lon2 / private_types.DEG2RAD)

	return *types.NewPosition(latPt, lonPt)
}

func normalizeDeg(deg float64) float64 {
	res := math.Mod(deg, 360.0)
	if res < 0 {
		res += 360.0
	}
	return res
}

func wrapLonRad(rad float64) float64 {
	for rad > math.Pi {
		rad -= 2 * math.Pi
	}
	for rad < -math.Pi {
		rad += 2 * math.Pi
	}
	return rad
}
