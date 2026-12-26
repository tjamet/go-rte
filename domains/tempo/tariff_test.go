package tempo

import (
	"testing"
	"time"
)

func paris(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// colours answers from a fixed calendar: the 10th is BLUE, the 11th WHITE and
// the 12th RED, every other day unknown.
func colours(d Date) (Colour, bool) {
	switch d {
	case Date{2027, time.January, 10}:
		return Blue, true
	case Date{2027, time.January, 11}:
		return White, true
	case Date{2027, time.January, 12}:
		return Red, true
	}
	return "", false
}

func wall(loc *time.Location, month time.Month, day, hour, min int) time.Time {
	return time.Date(2027, month, day, hour, min, 0, 0, loc)
}

func TestTariffDayOfChangesAtSix(t *testing.T) {
	loc := paris(t)
	if got, want := TariffDayOf(wall(loc, 1, 11, 5, 59), loc), (Date{2027, 1, 10}); got != want {
		t.Errorf("05:59 = %v, want %v", got, want)
	}
	if got, want := TariffDayOf(wall(loc, 1, 11, 6, 0), loc), (Date{2027, 1, 11}); got != want {
		t.Errorf("06:00 = %v, want %v", got, want)
	}
}

func TestStateAtPeakHours(t *testing.T) {
	loc := paris(t)
	s := StateAt(wall(loc, 1, 11, 12, 0), loc, colours)

	if s.Period != HP || s.Colour != White || s.TariffDay != (Date{2027, 1, 11}) {
		t.Fatalf("got %+v", s)
	}
	if !s.PeriodStart.Equal(wall(loc, 1, 11, 6, 0)) || !s.PeriodEnd.Equal(wall(loc, 1, 11, 22, 0)) {
		t.Errorf("period %v - %v", s.PeriodStart, s.PeriodEnd)
	}
	if s.NextPeriod != HC || s.NextPeriodColour != White || !s.NextPeriodKnown {
		t.Errorf("next period %v %v known=%v", s.NextPeriod, s.NextPeriodColour, s.NextPeriodKnown)
	}
	if !s.NextPeriodEnd.Equal(wall(loc, 1, 12, 6, 0)) {
		t.Errorf("NextPeriodEnd = %v", s.NextPeriodEnd)
	}
	if s.NextColour != Red || !s.NextKnown {
		t.Errorf("next day %v known=%v", s.NextColour, s.NextKnown)
	}
}

func TestStateAtSixBoundary(t *testing.T) {
	loc := paris(t)

	before := StateAt(wall(loc, 1, 11, 5, 59), loc, colours)
	if before.Period != HC || before.Colour != Blue || before.TariffDay != (Date{2027, 1, 10}) {
		t.Errorf("05:59 got %+v", before)
	}
	if !before.PeriodStart.Equal(wall(loc, 1, 10, 22, 0)) || !before.PeriodEnd.Equal(wall(loc, 1, 11, 6, 0)) {
		t.Errorf("05:59 period %v - %v", before.PeriodStart, before.PeriodEnd)
	}
	if before.NextPeriod != HP || before.NextPeriodColour != White || !before.NextPeriodEnd.Equal(wall(loc, 1, 11, 22, 0)) {
		t.Errorf("05:59 next %+v", before)
	}

	after := StateAt(wall(loc, 1, 11, 6, 0), loc, colours)
	if after.Period != HP || after.Colour != White {
		t.Errorf("06:00 got %+v", after)
	}
}

func TestStateAtTwentyTwoBoundary(t *testing.T) {
	loc := paris(t)

	before := StateAt(wall(loc, 1, 11, 21, 59), loc, colours)
	if before.Period != HP {
		t.Errorf("21:59 got %+v", before)
	}

	after := StateAt(wall(loc, 1, 11, 22, 0), loc, colours)
	if after.Period != HC || after.Colour != White || after.TariffDay != (Date{2027, 1, 11}) {
		t.Fatalf("22:00 got %+v", after)
	}
	if !after.PeriodStart.Equal(wall(loc, 1, 11, 22, 0)) || !after.PeriodEnd.Equal(wall(loc, 1, 12, 6, 0)) {
		t.Errorf("22:00 period %v - %v", after.PeriodStart, after.PeriodEnd)
	}
	if after.NextPeriod != HP || after.NextPeriodColour != Red || !after.NextPeriodEnd.Equal(wall(loc, 1, 12, 22, 0)) {
		t.Errorf("22:00 next %+v", after)
	}
}

func TestStateAtUnknownNextColour(t *testing.T) {
	loc := paris(t)
	s := StateAt(wall(loc, 1, 12, 12, 0), loc, colours)

	if s.Colour != Red {
		t.Errorf("Colour = %v", s.Colour)
	}
	if s.NextKnown || s.NextColour != "" {
		t.Errorf("next day %q known=%v, want unknown", s.NextColour, s.NextKnown)
	}
	if !s.NextPeriodKnown || s.NextPeriodColour != Red {
		t.Errorf("the next HC still belongs to today: %q known=%v", s.NextPeriodColour, s.NextPeriodKnown)
	}

	late := StateAt(wall(loc, 1, 12, 23, 0), loc, colours)
	if late.NextPeriod != HP || late.NextPeriodKnown || late.NextPeriodColour != "" {
		t.Errorf("tomorrow's HP is unknown, got %q known=%v", late.NextPeriodColour, late.NextPeriodKnown)
	}
}

func TestStateAtDSTNights(t *testing.T) {
	loc := paris(t)
	tests := []struct {
		name  string
		day   time.Month
		date  int
		night time.Duration
	}{
		{"spring forward, 28 March", 3, 27, 7 * time.Hour},
		{"fall back, 31 October", 10, 30, 9 * time.Hour},
		{"ordinary night", 5, 10, 8 * time.Hour},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inNight := StateAt(wall(loc, tt.day, tt.date, 23, 0), loc, colours)
			if inNight.Period != HC {
				t.Fatalf("Period = %v", inNight.Period)
			}
			if got := inNight.PeriodEnd.Sub(inNight.PeriodStart); got != tt.night {
				t.Errorf("current night lasts %v, want %v", got, tt.night)
			}

			inDay := StateAt(wall(loc, tt.day, tt.date, 12, 0), loc, colours)
			if got := inDay.NextPeriodEnd.Sub(inDay.PeriodEnd); got != tt.night {
				t.Errorf("next night lasts %v, want %v", got, tt.night)
			}
		})
	}
}
