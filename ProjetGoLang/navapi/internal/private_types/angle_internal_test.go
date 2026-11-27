package private_types

import (
	"math"
	"testing"
)

// Ces tests appellent directement les fonctions de décodage non exportées afin
// de couvrir les branches défensives que les expressions régulières de
// AngleFromString ne permettent pas d'atteindre.

func assertInternalDeg(t *testing.T, got *Angle, want float64) {
	t.Helper()
	if math.Abs(got.Deg()-want) > 1e-9 {
		t.Errorf("angle = %v°, attendu %v°", got.Deg(), want)
	}
}

func TestAngleFromStringDegMinHelper(t *testing.T) {
	// match = [texte complet, signe, degrés, minutes, secondes]
	t.Run("aucune correspondance", func(t *testing.T) {
		if _, err := angleFromString_angledecimaldegmin(nil); err == nil {
			t.Error("une erreur est attendue sans correspondance")
		}
	})
	t.Run("signe négatif", func(t *testing.T) {
		got, err := angleFromString_angledecimaldegmin([][]string{{"", "-", "15", "30", "36"}})
		if err != nil {
			t.Fatal(err)
		}
		assertInternalDeg(t, got, -15.51)
	})
	t.Run("seule la dernière correspondance est retenue", func(t *testing.T) {
		got, err := angleFromString_angledecimaldegmin([][]string{
			{"", "", "1", "1", "1"},
			{"", "", "2", "0", "0"},
		})
		if err != nil {
			t.Fatal(err)
		}
		assertInternalDeg(t, got, 2)
	})
	for name, match := range map[string][]string{
		"degrés illisibles":   {"", "", "x", "1", "1"},
		"minutes illisibles":  {"", "", "1", "x", "1"},
		"secondes illisibles": {"", "", "1", "1", "x"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := angleFromString_angledecimaldegmin([][]string{match}); err == nil {
				t.Error("une erreur est attendue")
			}
		})
	}
}

func TestAngleFromStringDecimalHelper(t *testing.T) {
	// match = [texte complet, signe, degrés, minutes décimales]
	t.Run("aucune correspondance", func(t *testing.T) {
		if _, err := angleFromString_angledecimal(nil); err == nil {
			t.Error("une erreur est attendue sans correspondance")
		}
	})
	t.Run("signe négatif", func(t *testing.T) {
		got, err := angleFromString_angledecimal([][]string{{"", "-", "15", "30"}})
		if err != nil {
			t.Fatal(err)
		}
		assertInternalDeg(t, got, -15.5)
	})
	for name, match := range map[string][]string{
		"degrés illisibles":  {"", "", "x", "1"},
		"minutes illisibles": {"", "", "1", "x"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := angleFromString_angledecimal([][]string{match}); err == nil {
				t.Error("une erreur est attendue")
			}
		})
	}
}

func TestAngleFromStringFloatHelper(t *testing.T) {
	// match = [texte complet, valeur]
	t.Run("aucune correspondance", func(t *testing.T) {
		if _, err := angleFromString_anglefloatant(nil); err == nil {
			t.Error("une erreur est attendue sans correspondance")
		}
	})
	t.Run("espaces dans la valeur", func(t *testing.T) {
		got, err := angleFromString_anglefloatant([][]string{{"", "- 15.5"}})
		if err != nil {
			t.Fatal(err)
		}
		assertInternalDeg(t, got, -15.5)
	})
	t.Run("valeur illisible", func(t *testing.T) {
		if _, err := angleFromString_anglefloatant([][]string{{"", "x"}}); err == nil {
			t.Error("une erreur est attendue")
		}
	})
}
