package main

import (
	"fmt"
	navLibs "navLib/sfa/navLibPkg"
	"navLib/sfa/outils"
)

func main() {
	// Paris
	var p1 *navLibs.Position = navLibs.NewPosition(navLibs.NewLatitude(48.8566, navLibs.N), navLibs.NewLongitude(2.3522, navLibs.E))
	var p2 *navLibs.Position = navLibs.NewPosition(navLibs.NewLatitude(43.2965, navLibs.N), navLibs.NewLongitude(5.3698, navLibs.E))

	d, _ := outils.Distance(*p1, *p2)

	fmt.Printf("Distance : %.2f km\n", d)
	fmt.Printf("Distance : %.2f mètres\n", d*1000)
}
