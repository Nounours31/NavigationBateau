package types_test

import (
	"testing"
	"time"

	"navapi/sfa/types"
)

func TestDateHeureFromString(t *testing.T) {
	for _, tc := range []struct {
		input     string
		wantDate  string
		wantHeure time.Duration
	}{
		{"12.50000 26/11/2026", "2026-11-26", 12*time.Hour + 30*time.Minute},
		{"06:07 2026/11/26", "2026-11-26", 6*time.Hour + 7*time.Minute},
		{"12:30.5000 2026/11/26", "2026-11-26", 12*time.Hour + 30*time.Minute + 30*time.Second},
		{"10:03:27 2026/11/26", "2026-11-26", 10*time.Hour + 3*time.Minute + 27*time.Second},
		{"26/11/2026 12:30:15.50", "2026-11-26", 12*time.Hour + 30*time.Minute + 15500*time.Millisecond},
		{"2026/11/26", "2026-11-26", 0},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got := types.DateHeureFromString(tc.input)
			if got == nil {
				t.Fatalf("DateHeureFromString(%q) a retourné nil", tc.input)
			}
			if gotDate := got.DateOnly().Format("2006-01-02"); gotDate != tc.wantDate {
				t.Errorf("date = %s, attendu %s", gotDate, tc.wantDate)
			}
			if formatted := got.String(); tc.wantHeure == 12*time.Hour+30*time.Minute && formatted != "12.50 26/11/26 [12:30:00 26/11/26]" {
				t.Errorf("String() = %q", formatted)
			}
			if got.HeureOnly() != tc.wantHeure {
				t.Errorf("heure = %s, attendu %s", got.HeureOnly(), tc.wantHeure)
			}
		})
	}
}

func TestDateHeureFromStringTimeOnlyUsesToday(t *testing.T) {
	got := types.DateHeureFromString("06.25000")
	if got == nil {
		t.Fatal("DateHeureFromString() a retourné nil")
	}
	now := time.Now()
	if got.DateOnly().Format("2006-01-02") != now.Format("2006-01-02") {
		t.Errorf("date = %s, attendu aujourd'hui (%s)", got.DateOnly().Format("2006-01-02"), now.Format("2006-01-02"))
	}
}

func TestDateHeureFromStringRejectsInvalidInput(t *testing.T) {
	for _, input := range []string{
		"",
		"24.00000",
		"24:00",
		"12:60",
		"12:60.0000",
		"12:30:60.00",
		"31/02/2026",
		"12.5 26/11/2026 extra",
	} {
		if got := types.DateHeureFromString(input); got != nil {
			t.Errorf("DateHeureFromString(%q) = %v, attendu nil", input, got)
		}
	}
}

func TestDateHeureSettersAndInterval(t *testing.T) {
	first := types.DateHeureFromString("12:00.0000 26/11/2026")
	if first == nil {
		t.Fatal("DateHeureFromString() a retourné nil pour first")
	}
	second := types.DateHeureFromString("26/11/2026 14:30:00.00")
	if second == nil {
		t.Fatal("DateHeureFromString() a retourné nil pour second")
	}
	if got := first.Interval(*second); got != 150*time.Minute {
		t.Errorf("Interval() = %s, attendu 2h30m", got)
	}

	first.SetDateOnly(time.Date(2027, time.January, 2, 0, 0, 0, 0, time.Local))
	if first.HeureOnly() != 12*time.Hour {
		t.Errorf("SetDate() a modifié l'heure: %s", first.HeureOnly())
	}
	first.SetHeureOnly(8 * time.Hour)
	if got := first.String(); got != "08.00 02/01/27 [08:00:00 02/01/27]" {
		t.Errorf("String() après setters = %q", got)
	}
}
