package types_test

import (
	"encoding/json"
	"navapi/sfa/types"
	"testing"
)

func TestPositionJSONRoundTrip(t *testing.T) {
	latitude, err := types.LatitudeFromString("48.5N")
	if err != nil {
		t.Fatal(err)
	}
	longitude, err := types.LongitudeFromString("2.25E")
	if err != nil {
		t.Fatal(err)
	}

	position := types.NewPosition(latitude, longitude)
	data, err := json.Marshal(position)
	if err != nil {
		t.Fatalf("MarshalJSON() : %v", err)
	}
	if got, want := string(data), `{"lat":48.5,"lon":2.25}`; got != want {
		t.Errorf("JSON = %s, attendu %s", got, want)
	}

	var decoded types.Position
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("UnmarshalJSON() : %v", err)
	}
	assertCoordinateNear(t, decoded.Latitude().Deg(), 48.5)
	assertCoordinateNear(t, decoded.Longitude().Deg(), 2.25)
}

func TestPositionUnmarshalRejectsMissingCoordinates(t *testing.T) {
	for _, input := range []string{
		`{"lat":48.5}`,
		`{"lon":2.25}`,
		`{`,
	} {
		t.Run(input, func(t *testing.T) {
			var position types.Position
			if err := json.Unmarshal([]byte(input), &position); err == nil {
				t.Errorf("UnmarshalJSON(%s) devrait retourner une erreur", input)
			}
		})
	}
}

func TestPositionStringAndAccessors(t *testing.T) {
	latitude, err := types.LatitudeFromString("48.5N")
	if err != nil {
		t.Fatal(err)
	}
	longitude, err := types.LongitudeFromString("2.25E")
	if err != nil {
		t.Fatal(err)
	}

	position := types.NewPosition(latitude, longitude)

	if got, want := position.String(), "48.50° (N 48.50° [N 48°30.00'] (N 48°30'0.00\")), 2.25° (E 2.25° [E 2°15.00'] (E 2°15'0.00\"))"; got != want {
		t.Errorf("String() = %q, attendu %q", got, want)
	}
	assertCoordinateNear(t, position.Latitude().Deg(), 48.5)
	assertCoordinateNear(t, position.Longitude().Deg(), 2.25)
}

func TestPositionUnmarshalRejectsInvalidCoordinates(t *testing.T) {
	for _, input := range []string{
		`{"lat":91,"lon":2}`,   // latitude hors limites
		`{"lat":48,"lon":181}`, // longitude hors limites
		`{"lat":"a","lon":2}`,  // latitude non numérique
	} {
		t.Run(input, func(t *testing.T) {
			var position types.Position
			if err := json.Unmarshal([]byte(input), &position); err == nil {
				t.Errorf("UnmarshalJSON(%s) devrait retourner une erreur", input)
			}
		})
	}
}
