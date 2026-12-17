package calendar

import (
	"fmt"
	"time"
)

const DateLayout = "2006-01-02"

// WeekStart defines which day begins a calendar week.
type WeekStart int

const (
	// SundayStart is the standard Sunday-to-Saturday week layout.
	SundayStart WeekStart = iota
	// MondayStart is the ISO-8601 Monday-to-Sunday week layout.
	MondayStart
)

func (w WeekStart) anchorWeekday() time.Weekday {
	switch w {
	case MondayStart:
		return time.Monday
	case SundayStart:
		return time.Sunday
	default:
		return time.Sunday
	}
}

func (w WeekStart) valid() bool {
	return w == SundayStart || w == MondayStart
}

// MonthGrid holds the ordered civil dates (YYYY-MM-DD) for a monthly calendar
// grid, which always contains 28, 35, or 42 days (multiples of 7).
type MonthGrid struct {
	Year      int
	Month     int
	WeekStart WeekStart
	Dates     []string
}

// BuildMonthGrid builds a monthly calendar date grid (28, 35, or 42 dates)
// for the given year, month (1..12), and week start layout using plain civil dates.
func BuildMonthGrid(year int, month int, weekStart WeekStart) (MonthGrid, error) {
	if month < 1 || month > 12 {
		return MonthGrid{}, fmt.Errorf("invalid month %d: must be between 1 and 12", month)
	}
	if !weekStart.valid() {
		return MonthGrid{}, fmt.Errorf("invalid weekStart %d", weekStart)
	}

	startDay := weekStart.anchorWeekday()
	firstOfMonth := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	lastOfMonth := firstOfMonth.AddDate(0, 1, -1)

	// Offset from startDay (0..6): e.g. if startDay is Monday, Monday=0 .. Sunday=6.
	leadingDays := (int(firstOfMonth.Weekday()) - int(startDay) + 7) % 7
	endOffset := (int(lastOfMonth.Weekday()) - int(startDay) + 7) % 7
	trailingDays := 6 - endOffset

	totalDays := leadingDays + lastOfMonth.Day() + trailingDays
	gridStart := firstOfMonth.AddDate(0, 0, -leadingDays)

	dates := make([]string, totalDays)
	for i := range totalDays {
		dates[i] = gridStart.AddDate(0, 0, i).Format(DateLayout)
	}

	return MonthGrid{
		Year:      year,
		Month:     month,
		WeekStart: weekStart,
		Dates:     dates,
	}, nil
}
