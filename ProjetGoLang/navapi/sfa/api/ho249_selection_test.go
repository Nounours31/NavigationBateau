package api

import (
	"reflect"
	"testing"
)

func TestSelectHO249StarsLimitsCountAndSpreadsAzimuths(t *testing.T) {
	candidates := []EtoileHO249{
		{Corps: Corps{Numero: 1, Magnitude: -1}, Zn: 0},
		{Corps: Corps{Numero: 2, Magnitude: -0.5}, Zn: 5},
		{Corps: Corps{Numero: 3, Magnitude: 0}, Zn: 10},
		{Corps: Corps{Numero: 4, Magnitude: 0.1}, Zn: 15},
		{Corps: Corps{Numero: 5, Magnitude: 0.2}, Zn: 20},
		{Corps: Corps{Numero: 6, Magnitude: 0.3}, Zn: 72},
		{Corps: Corps{Numero: 7, Magnitude: 0.4}, Zn: 144},
		{Corps: Corps{Numero: 8, Magnitude: 0.5}, Zn: 216},
		{Corps: Corps{Numero: 9, Magnitude: 0.6}, Zn: 288},
	}

	got := selectHO249Stars(candidates)
	if len(got) != ho249MaxStars {
		t.Fatalf("got %d stars, want %d", len(got), ho249MaxStars)
	}
	var numbers []int
	for _, star := range got {
		numbers = append(numbers, star.Corps.Numero)
	}
	if want := []int{1, 6, 7, 8, 9}; !reflect.DeepEqual(numbers, want) {
		t.Errorf("selected star numbers = %v, want the evenly spread azimuth set %v", numbers, want)
	}
}
