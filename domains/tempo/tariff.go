package tempo

import "time"

// Period is a billing period of the Tempo tariff.
type Period string

const (
	// HP is the peak period (heures pleines), 06:00 to 22:00.
	HP Period = "HP"
	// HC is the off-peak period (heures creuses), 22:00 to 06:00.
	HC Period = "HC"
)

const (
	// dayStartHour is when a tariff day, and the peak period, starts.
	dayStartHour = 6
	// offPeakStartHour is when the off-peak period starts.
	offPeakStartHour = 22
)

// State is what the Tempo tariff says at one instant: the tariff day, its
// colour, the current billing period and what follows.
//
// A tariff day runs from 06:00 to 06:00, unlike the calendar day RTE publishes
// a colour for. The off-peak hours from 22:00 to 06:00 belong to the tariff day
// that started at 06:00 the evening before. Every boundary is wall-clock time
// in the location given to StateAt, so the night of a DST change lasts 7 or 9
// hours rather than 8.
type State struct {
	// At is the instant the state describes.
	At time.Time
	// TariffDay is the calendar date the current tariff day started on.
	TariffDay Date
	// Colour is the colour of the current tariff day, empty when unknown.
	Colour Colour
	// NextColour is the colour of the next tariff day, empty when unknown.
	NextColour Colour
	// NextKnown is false while RTE has not published the next tariff day.
	NextKnown bool
	// Period is the current billing period.
	Period Period
	// PeriodStart is when the current period started.
	PeriodStart time.Time
	// PeriodEnd is when the current period ends, the next switch.
	PeriodEnd time.Time
	// NextPeriod is the period that follows the current one.
	NextPeriod Period
	// NextPeriodColour is the colour of the tariff day the next period applies
	// to, empty when unknown. It equals Colour during HP, whose following HC
	// belongs to the same tariff day, and NextColour during HC, whose following
	// HP starts the next tariff day.
	NextPeriodColour Colour
	// NextPeriodKnown is false when NextPeriodColour is not known yet.
	NextPeriodKnown bool
	// NextPeriodEnd is when the period after the current one ends.
	NextPeriodEnd time.Time
}

// TariffDayOf returns the tariff day instant falls in: the calendar date in loc
// of the last 06:00 at or before instant.
func TariffDayOf(instant time.Time, loc *time.Location) Date {
	local := instant.In(loc)
	day := DateOf(local, loc)
	if local.Hour() < dayStartHour {
		return day.Add(-1)
	}
	return day
}

// StateAt returns the tariff state at instant, reading colours through colour.
// colour reports false for a day RTE has not published.
func StateAt(instant time.Time, loc *time.Location, colour func(Date) (Colour, bool)) State {
	day := TariffDayOf(instant, loc)
	next := day.Add(1)
	s := State{At: instant, TariffDay: day}
	s.Colour, _ = colour(day)
	s.NextColour, s.NextKnown = colour(next)

	// at returns 06:00 or 22:00 of the calendar date d in loc.
	at := func(d Date, hour int) time.Time {
		return time.Date(d.Year, d.Month, d.Day, hour, 0, 0, 0, loc)
	}

	if local := instant.In(loc); local.Hour() >= dayStartHour && local.Hour() < offPeakStartHour {
		s.Period, s.NextPeriod = HP, HC
		s.PeriodStart, s.PeriodEnd = at(day, dayStartHour), at(day, offPeakStartHour)
		s.NextPeriodEnd = at(next, dayStartHour)
		s.NextPeriodColour, s.NextPeriodKnown = colour(day)
		return s
	}

	s.Period, s.NextPeriod = HC, HP
	s.PeriodEnd = at(next, dayStartHour)
	s.PeriodStart = at(day, offPeakStartHour)
	s.NextPeriodEnd = at(next, offPeakStartHour)
	s.NextPeriodColour, s.NextPeriodKnown = colour(next)
	return s
}
