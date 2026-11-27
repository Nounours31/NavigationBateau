package private_types_test

import (
	"encoding/json"
	"navapi/internal/private_types"
	"testing"
)

func TestSensString(t *testing.T) {
	for _, tc := range []struct {
		sens private_types.Sens
		want string
	}{
		{sens: private_types.Nord, want: "N"},
		{sens: private_types.Sud, want: "S"},
		{sens: private_types.Est, want: "E"},
		{sens: private_types.West, want: "W"},
		{sens: private_types.Sens("?"), want: "X"},
	} {
		if got := tc.sens.String(); got != tc.want {
			t.Errorf("Sens(%q).String() = %q, attendu %q", string(tc.sens), got, tc.want)
		}
	}
}

func TestSensMarshalJSON(t *testing.T) {
	for _, sens := range []private_types.Sens{
		private_types.Nord, private_types.Sud, private_types.Est, private_types.West,
	} {
		data, err := json.Marshal(sens)
		if err != nil {
			t.Fatalf("MarshalJSON(%q) : %v", string(sens), err)
		}
		if want := `"` + string(sens) + `"`; string(data) != want {
			t.Errorf("JSON = %s, attendu %s", data, want)
		}
	}
}

func TestSensMarshalJSONRejectsInvalidValue(t *testing.T) {
	if _, err := json.Marshal(private_types.Sens("Z")); err == nil {
		t.Error("MarshalJSON() d'un sens invalide devrait retourner une erreur")
	}
}

func TestSensUnmarshalJSON(t *testing.T) {
	for _, want := range []private_types.Sens{
		private_types.Nord, private_types.Sud, private_types.Est, private_types.West,
	} {
		var got private_types.Sens
		if err := json.Unmarshal([]byte(`"`+string(want)+`"`), &got); err != nil {
			t.Fatalf("UnmarshalJSON(%q) : %v", string(want), err)
		}
		if got != want {
			t.Errorf("UnmarshalJSON() = %q, attendu %q", string(got), string(want))
		}
	}
}

func TestSensUnmarshalJSONErrors(t *testing.T) {
	for _, input := range []string{
		`"Z"`, // valeur inconnue
		`""`,  // valeur vide
		`12`,  // pas une chaîne
	} {
		t.Run(input, func(t *testing.T) {
			var sens private_types.Sens
			if err := json.Unmarshal([]byte(input), &sens); err == nil {
				t.Errorf("UnmarshalJSON(%s) devrait retourner une erreur", input)
			}
		})
	}
}
