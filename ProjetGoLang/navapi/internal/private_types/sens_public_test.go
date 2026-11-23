package private_types_test

import (
	"navapi/internal/private_types"
	"testing"
)

func TestPublicSensAPI(t *testing.T) {
	tests := []struct {
		sens private_types.Sens
		want float64
	}{
		{sens: private_types.Nord, want: 1},
		{sens: private_types.Sud, want: -1},
		{sens: private_types.Est, want: 1},
		{sens: private_types.West, want: -1},
		{sens: private_types.Sens("?"), want: 0},
	}

	for _, test := range tests {
		if got := test.sens.Value(); got != test.want {
			t.Errorf("%q.Value() = %v, want %v", test.sens, got, test.want)
		}
	}
}
