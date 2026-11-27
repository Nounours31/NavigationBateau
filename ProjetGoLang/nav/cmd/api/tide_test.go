package main

import (
	"math"
	"testing"
)

func near(a, b, eps float64) bool { return math.Abs(a-b) <= eps }

func TestSineEndpointsAndMiddle(t *testing.T) {
	h1, h2, T := 5.0, 1.0, 360.0
	if !near(sineHeight(h1, h2, T, 0), 5.0, 1e-9) {
		t.Error("hauteur à t=0 incorrecte")
	}
	if !near(sineHeight(h1, h2, T, T), 1.0, 1e-9) {
		t.Error("hauteur à t=T incorrecte")
	}
	if !near(sineHeight(h1, h2, T, T/2), 3.0, 1e-9) {
		t.Error("hauteur à mi-marée incorrecte")
	}
}

func TestDozenRule(t *testing.T) {
	// BM 1 m -> PM 4,6 m sur 6 h : marnage 3,6 m, douzième = 0,3 m
	h1, h2, T := 1.0, 4.6, 360.0
	want := []float64{1.0, 1.3, 1.9, 2.8, 3.7, 4.3, 4.6} // fin de chaque heure
	for i, w := range want {
		if got := dozenHeight(h1, h2, T, float64(i)*60); !near(got, w, 1e-9) {
			t.Errorf("heure %d : got %.4f want %.4f", i, got, w)
		}
	}
}

func TestInverses(t *testing.T) {
	cases := [][3]float64{{5.2, 1.4, 372}, {1.4, 5.2, 372}, {0.8, 6.1, 400}}
	for _, c := range cases {
		h1, h2, T := c[0], c[1], c[2]
		for dt := 0.0; dt <= T; dt += 17 {
			if got := sineTime(h1, h2, T, sineHeight(h1, h2, T, dt)); !near(got, dt, 1e-4) {
				t.Errorf("sinus %v dt=%v got=%v", c, dt, got)
			}
			if got := dozenTime(h1, h2, T, dozenHeight(h1, h2, T, dt)); !near(got, dt, 1e-6) {
				t.Errorf("douzièmes %v dt=%v got=%v", c, dt, got)
			}
		}
	}
}

func TestComputeTideTimeMode(t *testing.T) {
	resp, err := computeTide(tideRequest{
		First:  tideExtreme{Time: "06:00", Height: 5.0, Kind: "high"},
		Second: tideExtreme{Time: "12:00", Height: 1.0, Kind: "low"},
		Query:  tideQuery{Mode: "time", Time: "09:00"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !near(resp.Sine.Height, 3.0, 1e-9) {
		t.Errorf("sinus : %v", resp.Sine.Height)
	}
	// 3 h après la PM = fin du 3e sixième... 3 douzièmes cumulés = 6/12 -> 3,0 m aussi
	if !near(resp.Dozen.Height, 3.0, 1e-9) {
		t.Errorf("douzièmes : %v", resp.Dozen.Height)
	}
	if resp.Rising || len(resp.Curve) != curveSamples+1 {
		t.Error("réponse inattendue")
	}
}

func TestComputeTideHeightModeNextDay(t *testing.T) {
	h := 3.0
	resp, err := computeTide(tideRequest{
		First:  tideExtreme{Time: "21:30", Height: 1.2, Kind: "low"},
		Second: tideExtreme{Time: "03:45", Height: 5.4, Kind: "high"}, // lendemain
		Query:  tideQuery{Mode: "height", Height: &h},
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.SecondDay != 1 || !resp.Rising {
		t.Errorf("lendemain / montant attendus : %+v", resp)
	}
	if resp.Sine.DayOffset != 1 || resp.Sine.Time <= "00:00" {
		t.Errorf("le résultat doit tomber le lendemain : %+v", resp.Sine)
	}
}

func TestDozenLessonConsistency(t *testing.T) {
	h := 3.0
	for _, q := range []tideQuery{
		{Mode: "time", Time: "09:00"},
		{Mode: "time", Time: "12:45"}, // fin exacte de la 6e heure
		{Mode: "time", Time: "06:30"}, // début
		{Mode: "height", Height: &h},
	} {
		resp, err := computeTide(tideRequest{
			First:  tideExtreme{Time: "06:30", Height: 5.2, Kind: "high"},
			Second: tideExtreme{Time: "12:45", Height: 1.4, Kind: "low"},
			Query:  q,
		})
		if err != nil {
			t.Fatal(err)
		}
		l := resp.Lesson
		if l == nil {
			t.Fatal("leçon absente")
		}
		if !near(l.Height, resp.Dozen.Height, 1e-9) {
			t.Errorf("%+v : hauteur leçon %v != douzièmes %v", q, l.Height, resp.Dozen.Height)
		}
		if !near(l.TwelfthsTotal, float64(l.TwelfthsBefore)+l.TwelfthsPartial, 1e-9) {
			t.Errorf("%+v : total de douzièmes incohérent", q)
		}
		if !near(l.TideHourMin*6, l.IntervalMin, 1e-9) || !near(l.Twelfth*12, l.Range, 1e-9) {
			t.Errorf("%+v : I/6 ou marnage/12 incohérent", q)
		}
		if l.Hours[5].Cumul != 12 || !near(l.Hours[5].HeightEnd, 1.4, 1e-9) {
			t.Errorf("%+v : fin de tableau incorrecte", q)
		}
	}

	// Exemple détaillé : 09:00 = 150 min après la PM, heure de marée 62,5 min
	resp, _ := computeTide(tideRequest{
		First:  tideExtreme{Time: "06:30", Height: 5.2, Kind: "high"},
		Second: tideExtreme{Time: "12:45", Height: 1.4, Kind: "low"},
		Query:  tideQuery{Mode: "time", Time: "09:00"},
	})
	l := resp.Lesson
	if l.FullHours != 2 || l.CurrentHour != 3 || l.TwelfthsBefore != 3 ||
		!near(l.PartFraction, 0.4, 1e-9) || !near(l.TwelfthsTotal, 4.2, 1e-9) {
		t.Errorf("exemple détaillé incorrect : %+v", l)
	}
}

func TestPressureCorrection(t *testing.T) {
	if !near(pressureCorrection(1013), 0, 1e-12) ||
		!near(pressureCorrection(1003), 0.10, 1e-12) ||
		!near(pressureCorrection(1023), -0.10, 1e-12) {
		t.Fatal("formule dh(cm) = 1013 - P incorrecte")
	}

	base := tideRequest{
		First:  tideExtreme{Time: "06:30", Height: 5.2, Kind: "high"},
		Second: tideExtreme{Time: "12:45", Height: 1.4, Kind: "low"},
		Query:  tideQuery{Mode: "time", Time: "09:00"},
	}
	ref, err := computeTide(base)
	if err != nil {
		t.Fatal(err)
	}
	if ref.Pressure != 1013 || ref.Correction != 0 {
		t.Errorf("sans pression : correction nulle attendue, got %+v", ref.Correction)
	}

	// Heure -> hauteur : toute la courbe est décalée de la correction.
	p := 1003.0
	base.Pressure = &p
	low, err := computeTide(base)
	if err != nil {
		t.Fatal(err)
	}
	if !near(low.Sine.Height, ref.Sine.Height+0.10, 1e-9) || !near(low.Dozen.Height, ref.Dozen.Height+0.10, 1e-9) {
		t.Errorf("hauteur corrigée incorrecte : %v vs %v", low.Sine.Height, ref.Sine.Height)
	}
	if !near(low.Curve[0].Sine, 5.3, 1e-9) || !near(low.Lesson.HeightFinal, low.Dozen.Height, 1e-9) {
		t.Error("courbe ou leçon non corrigée")
	}

	// Hauteur -> heure : demander 3,00 m à 1003 hPa = demander 2,90 m à 1013 hPa.
	h, hRef := 3.00, 2.90
	q := base
	q.Query = tideQuery{Mode: "height", Height: &h}
	r1, err := computeTide(q)
	if err != nil {
		t.Fatal(err)
	}
	q2 := base
	q2.Pressure = nil
	q2.Query = tideQuery{Mode: "height", Height: &hRef}
	r2, _ := computeTide(q2)
	if !near(r1.Sine.Elapsed, r2.Sine.Elapsed, 1e-9) || !near(r1.Sine.Height, 3.00, 1e-9) {
		t.Errorf("hauteur->heure avec pression incohérent : %v vs %v", r1.Sine.Elapsed, r2.Sine.Elapsed)
	}

	// Hors limites
	for _, bad := range []float64{500, 1500, math.NaN()} {
		b := bad
		base.Pressure = &b
		if _, err := computeTide(base); err == nil {
			t.Errorf("pression %v : une erreur était attendue", bad)
		}
	}
}

func TestComputeTideErrors(t *testing.T) {
	h := 9.0
	bad := []tideRequest{
		{First: tideExtreme{"06:00", 5, "high"}, Second: tideExtreme{"12:00", 1, "high"}, Query: tideQuery{Mode: "time", Time: "09:00"}},
		{First: tideExtreme{"06:00", 1, "high"}, Second: tideExtreme{"12:00", 5, "low"}, Query: tideQuery{Mode: "time", Time: "09:00"}},
		{First: tideExtreme{"06:00", 5, "high"}, Second: tideExtreme{"12:00", 1, "low"}, Query: tideQuery{Mode: "time", Time: "14:00"}},
		{First: tideExtreme{"06:00", 5, "high"}, Second: tideExtreme{"12:00", 1, "low"}, Query: tideQuery{Mode: "height", Height: &h}},
		{First: tideExtreme{"xx", 5, "high"}, Second: tideExtreme{"12:00", 1, "low"}, Query: tideQuery{Mode: "time", Time: "09:00"}},
		{First: tideExtreme{"06:00", 5, "high"}, Second: tideExtreme{"06:10", 1, "low"}, Query: tideQuery{Mode: "time", Time: "06:05"}},
	}
	for i, r := range bad {
		if _, err := computeTide(r); err == nil {
			t.Errorf("cas %d : une erreur était attendue", i)
		}
	}
}
