package main

import (
	"fmt"
	"navapi/sfa/api"
	"navapi/sfa/types"
)

func main() {
	// Paris
	var p1 *types.Position = types.NewPosition(types.NewLatitude(48.8566, types.N), types.NewLongitude(2.3522, types.E))
	var p2 *types.Position = types.NewPosition(types.NewLatitude(43.2965, types.N), types.NewLongitude(5.3698, types.E))

	d, _ := api.DistanceLoxoDromique(*p1, *p2)

	fmt.Printf("Distance : %.2f km\n", d)
	fmt.Printf("Distance : %.2f mètres\n", d*1000)
}
