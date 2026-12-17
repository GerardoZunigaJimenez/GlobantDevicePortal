package calendar

import (
	"fmt"
	"testing"
	"time"
)

func TestBuildMonthGrid(t *testing.T) {
	tests := []struct {
		name          string
		year          int
		month         int
		weekStart     WeekStart
		wantLength    int
		wantStartDate string
		wantEndDate   string
		wantMonthDays int
	}{
		{
			name:          "28-day Monday grid",
			year:          2021,
			month:         2,
			weekStart:     MondayStart,
			wantLength:    28,
			wantStartDate: "2021-02-01",
			wantEndDate:   "2021-02-28",
			wantMonthDays: 28,
		},
		{
			name:          "35-day Sunday grid",
			year:          2026,
			month:         4,
			weekStart:     SundayStart,
			wantLength:    35,
			wantStartDate: "2026-03-29",
			wantEndDate:   "2026-05-02",
			wantMonthDays: 30,
		},
		{
			name:          "42-day Sunday grid",
			year:          2026,
			month:         8,
			weekStart:     SundayStart,
			wantLength:    42,
			wantStartDate: "2026-07-26",
			wantEndDate:   "2026-09-05",
			wantMonthDays: 31,
		},
		{
			name:          "leap February crosses year boundaries",
			year:          2024,
			month:         2,
			weekStart:     MondayStart,
			wantLength:    35,
			wantStartDate: "2024-01-29",
			wantEndDate:   "2024-03-03",
			wantMonthDays: 29,
		},
		{
			name:          "December crosses into the next year",
			year:          2026,
			month:         12,
			weekStart:     MondayStart,
			wantLength:    35,
			wantStartDate: "2026-11-30",
			wantEndDate:   "2027-01-03",
			wantMonthDays: 31,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := BuildMonthGrid(test.year, test.month, test.weekStart)
			if err != nil {
				t.Fatalf("BuildMonthGrid() returned an unexpected error: %v", err)
			}

			if got.Year != test.year {
				t.Errorf("BuildMonthGrid().Year = %d, want %d", got.Year, test.year)
			}
			if got.Month != test.month {
				t.Errorf("BuildMonthGrid().Month = %d, want %d", got.Month, test.month)
			}
			if got.WeekStart != test.weekStart {
				t.Errorf("BuildMonthGrid().WeekStart = %d, want %d", got.WeekStart, test.weekStart)
			}
			if len(got.Dates) != test.wantLength {
				t.Fatalf("len(BuildMonthGrid().Dates) = %d, want %d", len(got.Dates), test.wantLength)
			}
			if got.Dates[0] != test.wantStartDate {
				t.Errorf("first grid date = %q, want %q", got.Dates[0], test.wantStartDate)
			}
			if got.Dates[len(got.Dates)-1] != test.wantEndDate {
				t.Errorf("last grid date = %q, want %q", got.Dates[len(got.Dates)-1], test.wantEndDate)
			}

			wantDate, err := time.Parse(DateLayout, test.wantStartDate)
			if err != nil {
				t.Fatalf("time.Parse(%q) returned an unexpected error: %v", test.wantStartDate, err)
			}
			for i, date := range got.Dates {
				if date != wantDate.Format(DateLayout) {
					t.Errorf("grid date at index %d = %q, want %q", i, date, wantDate.Format(DateLayout))
				}
				wantDate = wantDate.AddDate(0, 0, 1)
			}

			monthPrefix := fmt.Sprintf("%04d-%02d", test.year, test.month)
			monthDays := 0
			for _, date := range got.Dates {
				if len(date) >= len(monthPrefix) && date[:len(monthPrefix)] == monthPrefix {
					monthDays++
				}
			}
			if monthDays != test.wantMonthDays {
				t.Errorf("number of dates in target month = %d, want %d", monthDays, test.wantMonthDays)
			}
		})
	}
}

func TestBuildMonthGridInvalidInput(t *testing.T) {
	tests := []struct {
		name      string
		year      int
		month     int
		weekStart WeekStart
		wantError string
	}{
		{
			name:      "month below range",
			year:      2026,
			month:     0,
			weekStart: SundayStart,
			wantError: "invalid month 0: must be between 1 and 12",
		},
		{
			name:      "month above range",
			year:      2026,
			month:     13,
			weekStart: MondayStart,
			wantError: "invalid month 13: must be between 1 and 12",
		},
		{
			name:      "invalid week start",
			year:      2026,
			month:     1,
			weekStart: WeekStart(2),
			wantError: "invalid weekStart 2",
		},
		{
			name:      "invalid month takes precedence",
			year:      2026,
			month:     13,
			weekStart: WeekStart(2),
			wantError: "invalid month 13: must be between 1 and 12",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := BuildMonthGrid(test.year, test.month, test.weekStart)
			if err == nil {
				t.Fatal("BuildMonthGrid() returned no error for invalid input")
			}
			if err.Error() != test.wantError {
				t.Errorf("BuildMonthGrid() error = %q, want %q", err, test.wantError)
			}
			if got.Year != 0 || got.Month != 0 || got.WeekStart != 0 || len(got.Dates) != 0 {
				t.Errorf("BuildMonthGrid() = %#v, want an empty grid", got)
			}
		})
	}
}
