// Purpose: vérifier empiriquement le comportement de Latitude.SetDeg / Longitude.SetDeg
// pour des valeurs hors limites (négatives et positives).
// Demande : "peux tu controler" les deux comportements signalés (SetDeg(-100) / SetDeg(-190)).
// Un cas peut boucler à l'infini : lancer chaque cas dans un process séparé avec un timeout :
//
//	go test ./.agent-scripts/ -run 'TestNormaliseCheck/lat_-100' -timeout 5s -v
package agentscripts

import (
	"fmt"
	"testing"

	"navapi/sfa/types"
)

func TestNormaliseCheck(t *testing.T) {
	for _, x := range []float64{-100, -135, -90, 100, 135, 270} {
		x := x
		t.Run(fmt.Sprintf("lat_%v", x), func(t *testing.T) {
			lat := types.NewLatitude().SetDeg(x)
			t.Logf("RESULT Latitude.SetDeg(%v)  -> Deg=%v  angle=%v  sens=%v", x, lat.Deg(), lat.Angle().Deg(), lat.Sens().String())
		})
	}
	for _, x := range []float64{-190, -270, -180, 190, 350, 540} {
		x := x
		t.Run(fmt.Sprintf("lon_%v", x), func(t *testing.T) {
			lon := types.NewLongitude().SetDeg(x)
			t.Logf("RESULT Longitude.SetDeg(%v) -> Deg=%v  angle=%v  sens=%v", x, lon.Deg(), lon.Angle().Deg(), lon.Sens().String())
		})
	}
}
