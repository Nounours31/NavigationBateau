package types

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	decimalHourPattern   = regexp.MustCompile(`^\d{1,2}\.\d{1,5}$`)
	hourMinutePattern    = regexp.MustCompile(`^\d{1,2}:\d{1,2}$`)
	decimalMinutePattern = regexp.MustCompile(`^\d{1,2}:\d{1,2}\.\d{1,4}$`)
	secondsPattern       = regexp.MustCompile(`^\d{1,2}:\d{1,2}:\d{1,2}(\.\d{1,2})?$`)
)

// DateHeure stocke une date et une heure sous la forme d'un timestamp.
type DateHeure struct {
	timestamp time.Time
}

// Date retourne la date à minuit, dans le fuseau horaire du timestamp.
func NewDateHeure() *DateHeure {
	return &DateHeure{}
}

// DateOnly retourne la date à minuit, dans le fuseau horaire du timestamp.
func (this DateHeure) Get() time.Time {
	return this.timestamp
}

// SetDateOnly remplace la date en conservant l'heure.
func (this *DateHeure) Set(date time.Time) *DateHeure {
	this.timestamp = date.AddDate(0, 0, 0)
	return this
}

// DateOnly retourne la date à minuit, dans le fuseau horaire du timestamp.
func (this DateHeure) DateOnly() time.Time {
	year, month, day := this.timestamp.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, this.timestamp.Location())
}

// SetDateOnly remplace la date en conservant l'heure.
func (this *DateHeure) SetDateOnly(date time.Time) *DateHeure {
	year, month, day := date.Date()
	hour, minute, second := this.timestamp.Clock()
	this.timestamp = time.Date(year, month, day, hour, minute, second, this.timestamp.Nanosecond(), this.timestamp.Location())
	return this
}

// HeureOnly retourne la durée écoulée depuis minuit.
func (this DateHeure) HeureOnly() time.Duration {
	hour, minute, second := this.timestamp.Clock()
	return time.Duration(hour)*time.Hour +
		time.Duration(minute)*time.Minute +
		time.Duration(second)*time.Second +
		time.Duration(this.timestamp.Nanosecond())
}

// SetHeureOnly remplace l'heure et conserve la date, avec normalisation des débordements.
func (this *DateHeure) SetHeureOnly(heure time.Duration) *DateHeure {
	minuit := this.DateOnly()
	this.timestamp = minuit.Add(heure)
	return this
}

// Interval retourne la durée séparant cette valeur de l'autre timestamp.
func (this DateHeure) Interval(other DateHeure) time.Duration {
	return other.timestamp.Sub(this.timestamp)
}

// DateHeureFromString construit une DateHeure depuis les formats acceptés.
func DateHeureFromString(value string) *DateHeure {
	parts := strings.Fields(value)
	if len(parts) == 0 || len(parts) > 2 {
		return nil
	}

	var date time.Time
	var heure time.Duration
	hasDate, hasHeure := false, false
	for _, part := range parts {
		if strings.Contains(part, "/") {
			if hasDate {
				return nil
			}
			parsedDate, err := parseDate(part)
			if err != nil {
				return nil
			}
			date, hasDate = parsedDate, true
		} else {
			if hasHeure {
				return nil
			}
			parsedHeure, err := parseHeure(part)
			if err != nil {
				return nil
			}
			heure, hasHeure = parsedHeure, true
		}
	}

	now := time.Now()
	if !hasDate {
		year, month, day := now.In(time.Local).Date()
		date = time.Date(year, month, day, 0, 0, 0, 0, time.Local)
	}
	if !hasHeure {
		heure = 0
	}
	return &DateHeure{timestamp: date.Add(heure)}
}

// String retourne l'heure décimale et l'heure détaillée avec leur date.
func (this DateHeure) String() string {
	date := this.timestamp.Format("02/01/06")
	heure := this.HeureOnly()
	return fmt.Sprintf("%05.2f %s [%s %s]",
		float64(heure)/float64(time.Hour),
		date,
		this.timestamp.Format("15:04:05"),
		date,
	)
}

func parseDate(value string) (time.Time, error) {
	for _, layout := range []string{"02/01/2006", "2006/01/02"} {
		parsed, err := time.ParseInLocation(layout, value, time.Local)
		if err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("format de date invalide: %q", value)
}

func parseHeure(value string) (time.Duration, error) {
	if decimalHourPattern.MatchString(value) {
		hours, err := strconv.ParseFloat(value, 64)
		if err == nil && hours < 24 {
			return time.Duration(math.Round(hours * float64(time.Hour))), nil
		}
	}

	if hourMinutePattern.MatchString(value) {
		parts := strings.SplitN(value, ":", 2)
		hours, errHour := strconv.Atoi(parts[0])
		minutes, errMinute := strconv.Atoi(parts[1])
		if errHour == nil && errMinute == nil && hours < 24 && minutes < 60 {
			return time.Duration(hours)*time.Hour + time.Duration(minutes)*time.Minute, nil
		}
	}

	if decimalMinutePattern.MatchString(value) {
		parts := strings.SplitN(value, ":", 2)
		hours, errHour := strconv.Atoi(parts[0])
		minutes, errMinute := strconv.ParseFloat(parts[1], 64)
		if errHour == nil && errMinute == nil && hours < 24 && minutes < 60 {
			duration := time.Duration(hours)*time.Hour + time.Duration(math.Round(minutes*float64(time.Minute)))
			return duration, nil
		}
	}

	if secondsPattern.MatchString(value) {
		parts := strings.Split(value, ":")
		hours, errHour := strconv.Atoi(parts[0])
		minutes, errMinute := strconv.Atoi(parts[1])
		seconds, errSecond := strconv.ParseFloat(parts[2], 64)
		if errHour == nil && errMinute == nil && errSecond == nil &&
			hours < 24 && minutes < 60 && seconds < 60 {
			duration := time.Duration(hours)*time.Hour +
				time.Duration(minutes)*time.Minute +
				time.Duration(math.Round(seconds*float64(time.Second)))
			return duration, nil
		}
	}

	return 0, fmt.Errorf("format d'heure invalide: %q", value)
}
