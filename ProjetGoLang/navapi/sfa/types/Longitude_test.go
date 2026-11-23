package types_test

import (
	"navapi/internal/private_types"
	"navapi/sfa/types"
	"testing"
)

func TestCreateLongitudeFromString_Float(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double 01", Val: "E 15.23", Want: 15.23},
		{Name: "double 02", Val: "E15.23", Want: 15.23},
		{Name: "double 03", Val: "15.23E", Want: 15.23},
		{Name: "double 04", Val: "15.23 E", Want: 15.23},
		{Name: "double 05", Val: " 15.23  ", Want: 15.23},

		{Name: "double 01", Val: "W 15.23", Want: -15.23},
		{Name: "double 02", Val: "W15.23", Want: -15.23},
		{Name: "double 03", Val: "15.23W", Want: -15.23},
		{Name: "double 04", Val: "15.23 W", Want: -15.23},
		{Name: "double 05", Val: " -15.23  ", Want: -15.23},

		{Name: "double 20", Val: "E 15.23°", Want: 15.23},
		{Name: "double 20", Val: "15.23°E", Want: 15.23},
		{Name: "double 20", Val: "15.23° E", Want: 15.23},
		{Name: "double 20", Val: "W 15.23°", Want: -15.23},
		{Name: "double 20", Val: "15.23°W", Want: -15.23},
		{Name: "double 20", Val: "15.23° W", Want: -15.23},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LongitudeFromString(unCas.Val)
			if !got.EqualsFromDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestCreateLongitudeFromString_DecimalDegree(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double dec 1", Val: "E 15°23.23", Want: 15.387166666666},
		{Name: "double dec 1", Val: "E 15°23.23'", Want: 15.387166666666},
		{Name: "double dec 1", Val: "15°23.23E", Want: 15.387166666666},
		{Name: "double dec 1", Val: "15°23.23'E", Want: 15.387166666666},
		{Name: "double dec 11", Val: "W 15°23.23", Want: -15.3871666666663},
		{Name: "double dec 11", Val: "W 15°23.23'", Want: -15.387166666666},
		{Name: "double dec 11", Val: "15°23.23W", Want: -15.387166666666},
		{Name: "double dec 11", Val: "15°23.23'W", Want: -15.387166666666},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LongitudeFromString(unCas.Val)
			if !got.EqualsFromDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestCreateLongitudeFromString_DecimalDegreMinute(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double dec dec 01", Val: `E 15°23'05.05`, Want: 15.3847361111111},
		{Name: "double dec dec 02", Val: `E 15°23'05.05"`, Want: 15.3847361111111},
		{Name: "double dec dec 01", Val: `15°23'05.05E`, Want: 15.3847361111111},
		{Name: "double dec dec 02", Val: `15°23'05.05"E`, Want: 15.3847361111111},

		{Name: "double dec dec 01", Val: `W 15°23'05.05`, Want: -15.3847361111111},
		{Name: "double dec dec 02", Val: `W 15°23'05.05"`, Want: -15.3847361111111},
		{Name: "double dec dec 01", Val: `15°23'05.05W`, Want: -15.3847361111111},
		{Name: "double dec dec 02", Val: `15°23'05.05"W`, Want: -15.3847361111111},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LongitudeFromString(unCas.Val)
			if !got.EqualsFromDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}
