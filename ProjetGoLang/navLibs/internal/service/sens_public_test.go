package service_test

import (
	"testing"

	"navLib/internal/service"
)

func TestPublicSensAPI(t *testing.T) {
	tests := []struct {
		sens service.Sens
		want float64
	}{
		{sens: service.Nord, want: 1},
		{sens: service.Sud, want: -1},
		{sens: service.Est, want: 1},
		{sens: service.West, want: -1},
		{sens: service.Sens("?"), want: 0},
	}

	for _, test := range tests {
		if got := test.sens.Value(); got != test.want {
			t.Errorf("%q.Value() = %v, want %v", test.sens, got, test.want)
		}
	}
}
