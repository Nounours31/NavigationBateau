package types_test

import (
	"navapi/internal/private_types"
	"navapi/sfa/types"
	"testing"
)

func TestCreateLatitudeFromString_Float(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double 01", Val: "N 15.23", Want: 15.23},
		{Name: "double 02", Val: "N15.23", Want: 15.23},
		{Name: "double 03", Val: "15.23N", Want: 15.23},
		{Name: "double 04", Val: "15.23 N", Want: 15.23},
		{Name: "double 05", Val: " 15.23  ", Want: 15.23},

		{Name: "double 01", Val: "S 15.23", Want: -15.23},
		{Name: "double 02", Val: "S15.23", Want: -15.23},
		{Name: "double 03", Val: "15.23S", Want: -15.23},
		{Name: "double 04", Val: "15.23 S", Want: -15.23},
		{Name: "double 05", Val: " -15.23  ", Want: -15.23},

		{Name: "double 20", Val: "N 15.23°", Want: 15.23},
		{Name: "double 20", Val: "15.23°N", Want: 15.23},
		{Name: "double 20", Val: "15.23° N", Want: 15.23},
		{Name: "double 20", Val: "S 15.23°", Want: -15.23},
		{Name: "double 20", Val: "15.23°S", Want: -15.23},
		{Name: "double 20", Val: "15.23° S", Want: -15.23},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LatitudeFromString(unCas.Val)
			if !got.EqualsInDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestCreateLatitudeFromString_DecimalDegree(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double dec 1", Val: "N 15°23.23", Want: 15.387166666666},
		{Name: "double dec 1", Val: "N 15°23.23'", Want: 15.387166666666},
		{Name: "double dec 1", Val: "15°23.23N", Want: 15.387166666666},
		{Name: "double dec 1", Val: "15°23.23'N", Want: 15.387166666666},
		{Name: "double dec 11", Val: "S 15°23.23", Want: -15.3871666666663},
		{Name: "double dec 11", Val: "S 15°23.23'", Want: -15.387166666666},
		{Name: "double dec 11", Val: "15°23.23S", Want: -15.387166666666},
		{Name: "double dec 11", Val: "15°23.23'S", Want: -15.387166666666},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LatitudeFromString(unCas.Val)
			if !got.EqualsInDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}

func TestCreateLatitudeFromString_DecimalDegreMinute(t *testing.T) {
	var allCasDeTest []private_types.TestCasesFromString = []private_types.TestCasesFromString{
		{Name: "double dec dec 01", Val: `N 15°23'05.05`, Want: 15.3847361111111},
		{Name: "double dec dec 02", Val: `N 15°23'05.05"`, Want: 15.3847361111111},
		{Name: "double dec dec 01", Val: `15°23'05.05N`, Want: 15.3847361111111},
		{Name: "double dec dec 02", Val: `15°23'05.05"N`, Want: 15.3847361111111},

		{Name: "double dec dec 01", Val: `S 15°23'05.05`, Want: -15.3847361111111},
		{Name: "double dec dec 02", Val: `S 15°23'05.05"`, Want: -15.3847361111111},
		{Name: "double dec dec 01", Val: `15°23'05.05S`, Want: -15.3847361111111},
		{Name: "double dec dec 02", Val: `15°23'05.05"S`, Want: -15.3847361111111},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.Name, func(t *testing.T) {
			got, _ := types.LatitudeFromString(unCas.Val)
			if !got.EqualsInDeg(unCas.Want) {
				t.Errorf("FromString(%s) = %f; attendu %f", unCas.Val, got.Deg(), unCas.Want)
			}
		})
	}
}
