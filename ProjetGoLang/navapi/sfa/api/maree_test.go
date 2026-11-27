package api

import (
	"fmt"
	"math"
	"navapi/sfa/types"
	"testing"
	"time"
)

func mustDateHeure(t *testing.T, value string) types.DateHeure {
	t.Helper()
	dateHeure := types.DateHeureFromString(value)
	if dateHeure == nil {
		t.Fatalf("DateHeureFromString(%q) a retourné nil", value)
	}
	return *dateHeure
}

func TestMareePourUneHauteurDonnee(t *testing.T) {
	var p1 PointMaree = PointMaree{
		Heure:   mustDateHeure(t, "6:33"),
		Hauteur: 4.7,
	}
	_logger.Debug(fmt.Sprintf("H:%s / h:%.2f", p1.Heure.String(), p1.Hauteur))

	var p2 PointMaree = PointMaree{
		Heure:   mustDateHeure(t, "13:16"),
		Hauteur: 1.7,
	}
	_logger.Debug(fmt.Sprintf("H:%s / h:%.2f", p2.Heure.String(), p2.Hauteur))

	want := mustDateHeure(t, "10:03:27")
	_logger.Debug(fmt.Sprintf("Want:%s", want.String()))

	got := MareePourUneHauteurDonnee(p1, p2, 3.1)
	_logger.Debug(fmt.Sprintf("got:%s", got.String()))

	if math.Abs(got.Interval(want).Seconds()) > 1 {
		t.Errorf("Distance attendue à 0 pour deux points identiques")
	}

}

type testCases struct {
	name    string
	p1      PointMaree
	p2      PointMaree
	hauteur float64
	want    types.DateHeure
}

func TestMultipleKO(t *testing.T) {
	var allCasDeTest []testCases = []testCases{
		{name: "test1",
			p1: PointMaree{
				Heure:   *types.DateHeureFromString("6:33"),
				Hauteur: 4.7,
			},
			p2: PointMaree{
				Heure:   *types.DateHeureFromString("13:16"),
				Hauteur: 4.7,
			},
			hauteur: 3.1,
			want:    *types.NewDateHeure(),
		},
	}

	for _, unCas := range allCasDeTest {
		t.Run(unCas.name, func(t *testing.T) {
			got := MareePourUneHauteurDonnee(unCas.p1, unCas.p2, unCas.hauteur)
			if math.Abs(got.Interval(unCas.want).Seconds()) > 1 {
				t.Errorf("FromString(%s) = %s; attendu %s", unCas.name, got.String(), unCas.want.String())
			}
		})
	}
}

var allCasDeTest = func() []testCases {
	p1_all := PointMaree{
		Heure:   *types.DateHeureFromString("6:00"),
		Hauteur: 0,
	}
	p2_all := PointMaree{
		Heure:   *types.DateHeureFromString("12:00"),
		Hauteur: 12,
	}

	allCases := []testCases{
		{name: "test0",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 0.0,
			want:    *types.DateHeureFromString("06:00"),
		},
		{name: "test1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 0.001,
			want:    *types.DateHeureFromString("06:00"),
		},
		{name: "test2",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 0.5,
			want:    *types.DateHeureFromString("06:30"),
		},
		{name: "test3",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 0.999,
			want:    *types.DateHeureFromString("06:59:56.40"),
		},
		{name: "test3.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 1,
			want:    *types.DateHeureFromString("07:00"),
		},
		{name: "test3.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 1.00001,
			want:    *types.DateHeureFromString("07:00"),
		},
		{name: "test4",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 1.5,
			want:    *types.DateHeureFromString("07:15"),
		},
		{name: "test4.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 2.0,
			want:    *types.DateHeureFromString("07:30"),
		},
		{name: "test5",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 2.5,
			want:    *types.DateHeureFromString("07:45"),
		},
		{name: "test5.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 3.0,
			want:    *types.DateHeureFromString("08:00"),
		},
		{name: "test6",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 3.5,
			want:    *types.DateHeureFromString("08:10"),
		},
		{name: "test6.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 4.0,
			want:    *types.DateHeureFromString("08:20"),
		},
		{name: "test7",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 4.5,
			want:    *types.DateHeureFromString("08:30"),
		},
		{name: "test7.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 5.0,
			want:    *types.DateHeureFromString("08:40"),
		},
		{name: "test8",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 5.5,
			want:    *types.DateHeureFromString("08:50"),
		},
		{name: "test8.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 6.0,
			want:    *types.DateHeureFromString("09:00"),
		},
		{name: "test9",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 6.5,
			want:    *types.DateHeureFromString("09:10"),
		},
		{name: "test9.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 7.0,
			want:    *types.DateHeureFromString("09:20"),
		},
		{name: "test10",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 7.5,
			want:    *types.DateHeureFromString("09:30"),
		},
		{name: "test10.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 8.0,
			want:    *types.DateHeureFromString("09:40"),
		},
		{name: "test11",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 8.5,
			want:    *types.DateHeureFromString("09:50"),
		},
		{name: "test11.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 9.0,
			want:    *types.DateHeureFromString("10:00"),
		},
		{name: "test12",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 9.5,
			want:    *types.DateHeureFromString("10:15"),
		},
		{name: "test12.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 10.0,
			want:    *types.DateHeureFromString("10:30"),
		},
		{name: "test4",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 10.5,
			want:    *types.DateHeureFromString("10:45"),
		},
		{name: "test4.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 11.0,
			want:    *types.DateHeureFromString("11:00"),
		},
		{name: "test4",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 11.5,
			want:    *types.DateHeureFromString("11:30"),
		},
		{name: "test4.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 11.999,
			want:    *types.DateHeureFromString("12:00"),
		},
		{name: "test4.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 12,
			want:    *types.DateHeureFromString("12:00"),
		},
		{name: "test4.1",
			p1:      p1_all,
			p2:      p2_all,
			hauteur: 12.01,
			want:    *types.NewDateHeure(),
		},
	}

	p1_desc := PointMaree{
		Heure:   *types.DateHeureFromString("12:00"),
		Hauteur: 12,
	}
	p2_desc := PointMaree{
		Heure:   *types.DateHeureFromString("18:00"),
		Hauteur: 0,
	}
	descendingOffsetsMinutes := []int{
		0, 30, 60, 75, 90, 105, 120, 130, 140, 150,
		160, 170, 180, 190, 200, 210, 220, 230, 240,
		255, 270, 285, 300, 330, 360,
	}
	for index, offsetMinutes := range descendingOffsetsMinutes {
		height := 12 - float64(index)*0.5
		want := types.NewDateHeure().Set(p1_desc.Heure.Get().Add(time.Duration(offsetMinutes) * time.Minute))
		allCases = append(allCases, testCases{
			name:    fmt.Sprintf("descente_%.1f", height),
			p1:      p1_desc,
			p2:      p2_desc,
			hauteur: height,
			want:    *want,
		})
	}
	return allCases
}()

func TestMultiple(t *testing.T) {
	for _, unCas := range allCasDeTest {
		t.Run(unCas.name, func(t *testing.T) {
			got := MareePourUneHauteurDonnee(unCas.p1, unCas.p2, unCas.hauteur)
			if math.Abs(got.Interval(unCas.want).Seconds()) > 1 {
				msg := fmt.Sprintf("FromString(%s) = %s; attendu %s", unCas.name, got.String(), unCas.want.String())
				_logger.Error(msg)
				t.Errorf("%s", msg)
			}
		})
	}
}

func TestMaree_diff_dz_cosinus(t *testing.T) {
	for _, tc := range allCasDeTest {
		t.Run(tc.name, func(t *testing.T) {
			dz, dzErr := MareePourUneHauteurDonnee_douzieme(tc.p1, tc.p2, tc.hauteur)
			cosinus, cosinusErr := TimeForHeight(tc.p1, tc.p2, tc.hauteur)

			if dzErr != nil || cosinusErr != nil {
				if dzErr == nil || cosinusErr == nil {
					t.Fatalf("les méthodes ne s'accordent pas sur la validité: douzièmes=%v, cosinus=%v", dzErr, cosinusErr)
				}
				t.Logf("les deux méthodes rejettent la hauteur %.3f: douzièmes=%v, cosinus=%v", tc.hauteur, dzErr, cosinusErr)
				return
			}

			absoluteDifference := math.Abs(cosinus.Interval(*dz).Minutes())

			dzTime := dz.Get()
			cosinusTime := cosinus.Get()

			msg := fmt.Sprintf("%s: douzièmes=%s, cosinus=%s, différenceDZ-COS=%.2f, ",
				tc.name, dzTime.Format("15:04:05"), cosinusTime.Format("15:04:05"), absoluteDifference)

			t.Logf("%s", msg)
			_logger.Debug(msg)

			start, end := tc.p1.Heure.Get(), tc.p2.Heure.Get()
			if dzTime.Before(start) || dzTime.After(end) {
				t.Errorf("la méthode des douzièmes sort de l'intervalle [%s, %s]: %s", start, end, dzTime)
			}
			if cosinusTime.Before(start) || cosinusTime.After(end) {
				t.Errorf("la méthode cosinus sort de l'intervalle [%s, %s]: %s", start, end, cosinusTime)
			}
		})
	}
}

func TestMareeCosinus(t *testing.T) {
	p1Time := types.DateHeureFromString("06:00 26/11/2026")
	p2Time := types.DateHeureFromString("12:00 26/11/2026")
	if p1Time == nil || p2Time == nil {
		t.Fatal("échec de création des dates de test")
	}

	for _, tc := range []struct {
		name     string
		p1Height float64
		p2Height float64
		target   float64
		offset   time.Duration
	}{
		{name: "mi-marnage", p1Height: 0, p2Height: 12, target: 6, offset: 3 * time.Hour},
		{name: "premier-tiers-montant", p1Height: 0, p2Height: 12, target: 3, offset: 2 * time.Hour},
		{name: "dernier-tiers-descendant", p1Height: 12, p2Height: 0, target: 9, offset: 2 * time.Hour},
		{name: "formule-pres-de-p1", p1Height: 0, p2Height: 12, target: 0.001, offset: 2*time.Minute + 6*time.Second},
		{name: "borne-p1", p1Height: 0, p2Height: 12, target: 0, offset: 0},
		{name: "formule-pres-de-p2", p1Height: 0, p2Height: 12, target: 11.999, offset: 5*time.Hour + 57*time.Minute + 54*time.Second},
		{name: "borne-p2", p1Height: 0, p2Height: 12, target: 12, offset: 6 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := TimeForHeight(
				PointMaree{Heure: *p1Time, Hauteur: tc.p1Height},
				PointMaree{Heure: *p2Time, Hauteur: tc.p2Height},
				tc.target,
			)
			if err != nil {
				t.Fatalf("maree_cosinus() : %v", err)
			}
			want := p1Time.Get().Add(tc.offset)
			if difference := got.Get().Sub(want); difference < -time.Second || difference > time.Second {
				t.Errorf("heure = %s, attendu %s", got.Get(), want)
			}
		})
	}
}

func TestMareeCosinusRejectsInvalidInputs(t *testing.T) {
	p1Time := types.DateHeureFromString("06:00 26/11/2026")
	p2Time := types.DateHeureFromString("12:00 26/11/2026")
	if p1Time == nil || p2Time == nil {
		t.Fatal("échec de création des dates de test")
	}

	for _, tc := range []struct {
		name   string
		p1     PointMaree
		p2     PointMaree
		target float64
	}{
		{
			name:   "hors-marnage",
			p1:     PointMaree{Heure: *p1Time, Hauteur: 0},
			p2:     PointMaree{Heure: *p2Time, Hauteur: 12},
			target: 13,
		},
		{
			name:   "hauteurs-egales",
			p1:     PointMaree{Heure: *p1Time, Hauteur: 2},
			p2:     PointMaree{Heure: *p2Time, Hauteur: 2},
			target: 2,
		},
		{
			name:   "ordre-chronologique-invalide",
			p1:     PointMaree{Heure: *p2Time, Hauteur: 0},
			p2:     PointMaree{Heure: *p1Time, Hauteur: 12},
			target: 6,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := TimeForHeight(tc.p1, tc.p2, tc.target); err == nil || got != nil {
				t.Errorf("maree_cosinus() = (%v, %v), une erreur est attendue", got, err)
			}
		})
	}
}
