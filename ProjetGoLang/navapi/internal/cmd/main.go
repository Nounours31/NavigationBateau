package main

import (
	"fmt"
	"navapi/sfa/api"
	"navapi/sfa/types"
)

func main() {
	// Paris
	var p1 *types.Position = types.NewPosition(
		types.NewLatitude().SetDeg(48.8566).SetSens(types.N),
		types.NewLongitude().SetDeg(2.3522).SetSens(types.E))

	var p2 *types.Position = types.NewPosition(
		types.NewLatitude().SetDeg(43.2965).SetSens(types.N),
		types.NewLongitude().SetDeg(5.3698).SetSens(types.E))

	d := api.CalculateNavigation(*p1, *p2)

	fmt.Printf("Distance : %.2f km\n", d.Loxo().Distance())
	fmt.Printf("Distance : %.2f mètres\n", d.Loxo().Distance())
}
