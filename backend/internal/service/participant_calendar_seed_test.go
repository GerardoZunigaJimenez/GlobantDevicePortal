package service

import (
	"errors"
	"regexp"
	"testing"
	"time"

	"GlobantDevicePortal/internal/calendar"
	"GlobantDevicePortal/internal/compliance"
	"GlobantDevicePortal/internal/contracts"
	"GlobantDevicePortal/internal/entities"
	"GlobantDevicePortal/internal/loader"
	"GlobantDevicePortal/internal/storage"
)

var calendarMonthPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

func loadSeedBackedCalendar(t *testing.T) (ParticipantCalendar, loader.SeedData) {
	t.Helper()

	data, err := loader.LoadSeed("../../../seed")
	if err != nil {
		t.Fatalf("load real seed data: %v", err)
	}
	if len(data.Participants) == 0 || len(data.DailyRecords) == 0 {
		t.Fatal("seed data must contain real participants and daily records")
	}

	return NewParticipantCalendar(storage.NewSeedStore(data)), data
}

func TestSeedBackedParticipantCalendarGridContracts(t *testing.T) {
	t.Parallel()

	svc, data := loadSeedBackedCalendar(t)
	participant, ok := seedParticipant(data, "A1001")
	if !ok {
		t.Fatal("seed participant A1001 not found")
	}

	tests := []struct {
		name      string
		month     string
		weekStart calendar.WeekStart
		wantDays  int
	}{
		{name: "Sunday 28-day grid", month: "2015-02", wantDays: 28},
		{name: "Sunday 35-day grid", month: "2026-04", wantDays: 35},
		{name: "Sunday 42-day grid", month: "2026-08", wantDays: 42},
		{name: "Monday 28-day grid", month: "2021-02", weekStart: calendar.MondayStart, wantDays: 28},
		{name: "Monday 35-day grid", month: "2024-02", weekStart: calendar.MondayStart, wantDays: 35},
		{name: "Monday 42-day grid", month: "2026-03", weekStart: calendar.MondayStart, wantDays: 42},
		{name: "zero-padded January", month: "2026-01", weekStart: calendar.MondayStart, wantDays: 35},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			parsedMonth, err := time.Parse("2006-01", tc.month)
			if err != nil {
				t.Fatalf("parse test month %q: %v", tc.month, err)
			}
			got, err := svc.GetParticipantCalendar(contracts.GetParticipantCalendarRequest{
				ParticipantID: participant.ParticipantID,
				Year:          parsedMonth.Year(),
				Month:         int(parsedMonth.Month()),
				WeekStart:     tc.weekStart,
				AsOf:          "2026-10-21",
			})
			if err != nil {
				t.Fatalf("GetParticipantCalendar() error = %v", err)
			}
			if got.ParticipantID != participant.ParticipantID || got.Site != participant.Site {
				t.Errorf("participant metadata = (%q, %q), want (%q, %q)", got.ParticipantID, got.Site, participant.ParticipantID, participant.Site)
			}
			if !calendarMonthPattern.MatchString(got.Month) || got.Month != tc.month {
				t.Errorf("month = %q, want zero-padded YYYY-MM %q", got.Month, tc.month)
			}
			if len(got.Days) != tc.wantDays {
				t.Fatalf("days length = %d, want %d", len(got.Days), tc.wantDays)
			}

			records := seedRecordsFor(data, participant.ParticipantID)
			for _, day := range got.Days {
				record := records[day.Date]
				wantEval, err := compliance.EvaluateDay(compliance.EvaluationInput{
					Date:      day.Date,
					AsOf:      "2026-10-21",
					WearHours: record.WearHours,
					SyncCount: record.SyncCount,
				})
				if err != nil {
					t.Fatalf("EvaluateDay(%q): %v", day.Date, err)
				}
				if day.Wear.Hours != record.WearHours || day.Wear.Met != wantEval.WearMet {
					t.Errorf("%s wear = %+v, want hours=%v met=%t from seed and EvaluateDay", day.Date, day.Wear, record.WearHours, wantEval.WearMet)
				}
				if day.Sync.Count != record.SyncCount || day.Sync.Met != wantEval.SyncMet {
					t.Errorf("%s sync = %+v, want count=%d met=%t from seed and EvaluateDay", day.Date, day.Sync, record.SyncCount, wantEval.SyncMet)
				}
				if day.State != wantEval.State {
					t.Errorf("%s state = %q, want %q from EvaluateDay", day.Date, day.State, wantEval.State)
				}
			}
		})
	}
}

func TestSeedBackedParticipantCalendarBoundaryStates(t *testing.T) {
	t.Parallel()

	svc, data := loadSeedBackedCalendar(t)
	tests := []struct {
		name          string
		participantID string
		date          string
		asOf          string
		wantState     compliance.DayState
		wantHours     float64
		wantWearMet   bool
		wantSync      int
		wantSyncMet   bool
		hasRecord     bool
	}{
		{name: "exact wear threshold is met", participantID: "A1010", date: "2026-10-16", asOf: "2026-10-21", wantState: compliance.StateMet, wantHours: 16, wantWearMet: true, wantSync: 1, wantSyncMet: true, hasRecord: true},
		{name: "below wear threshold is unmet", participantID: "A1010", date: "2026-10-17", asOf: "2026-10-21", wantState: compliance.StateUnmet, wantHours: 15.9, wantSync: 1, wantSyncMet: true, hasRecord: true},
		{name: "above wear threshold is met", participantID: "A1010", date: "2026-10-20", asOf: "2026-10-21", wantState: compliance.StateMet, wantHours: 18, wantWearMet: true, wantSync: 2, wantSyncMet: true, hasRecord: true},
		{name: "missing seed day has no activity", participantID: "A1001", date: "2026-10-18", asOf: "2026-10-21", wantState: compliance.StateNoActivity},
		{name: "as-of day with zero sync waits", participantID: "A1001", date: "2026-10-21", asOf: "2026-10-21", wantState: compliance.StateWaitingToSync, wantHours: 6.5, wantSync: 0, hasRecord: true},
		{name: "same date is future before as-of boundary", participantID: "A1001", date: "2026-10-21", asOf: "2026-10-20", wantState: compliance.StateFuture, wantHours: 6.5, wantSync: 0, hasRecord: true},
		{name: "date after as-of is future", participantID: "A1010", date: "2026-10-22", asOf: "2026-10-21", wantState: compliance.StateFuture},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if _, ok := seedParticipant(data, tc.participantID); !ok {
				t.Fatalf("seed participant %q not found", tc.participantID)
			}
			_, hasRecord := seedRecordFor(data, tc.participantID, tc.date)
			if hasRecord != tc.hasRecord {
				t.Fatalf("seed record for %s/%s exists = %t, want %t", tc.participantID, tc.date, hasRecord, tc.hasRecord)
			}
			got, err := svc.GetParticipantCalendar(contracts.GetParticipantCalendarRequest{
				ParticipantID: tc.participantID,
				Year:          2026,
				Month:         10,
				WeekStart:     calendar.SundayStart,
				AsOf:          tc.asOf,
			})
			if err != nil {
				t.Fatalf("GetParticipantCalendar() error = %v", err)
			}
			day, ok := calendarDayByDate(got.Days, tc.date)
			if !ok {
				t.Fatalf("calendar day %s not found", tc.date)
			}
			if day.State != tc.wantState {
				t.Errorf("%s state = %q, want %q", tc.date, day.State, tc.wantState)
			}
			if day.Wear.Hours != tc.wantHours || day.Wear.Met != tc.wantWearMet {
				t.Errorf("%s wear = %+v, want hours=%v met=%t", tc.date, day.Wear, tc.wantHours, tc.wantWearMet)
			}
			if day.Sync.Count != tc.wantSync || day.Sync.Met != tc.wantSyncMet {
				t.Errorf("%s sync = %+v, want count=%d met=%t", tc.date, day.Sync, tc.wantSync, tc.wantSyncMet)
			}
		})
	}
}

func TestSeedBackedParticipantCalendarErrors(t *testing.T) {
	t.Parallel()

	svc, _ := loadSeedBackedCalendar(t)
	tests := []struct {
		name    string
		request contracts.GetParticipantCalendarRequest
		wantErr error
	}{
		{name: "unknown participant", request: contracts.GetParticipantCalendarRequest{ParticipantID: "not-seeded", Year: 2026, Month: 10, AsOf: "2026-10-21"}, wantErr: ErrParticipantNotFound},
		{name: "missing participant ID", request: contracts.GetParticipantCalendarRequest{Year: 2026, Month: 10, AsOf: "2026-10-21"}, wantErr: ErrInvalidInput},
		{name: "invalid month", request: contracts.GetParticipantCalendarRequest{ParticipantID: "A1001", Year: 2026, Month: 13, AsOf: "2026-10-21"}, wantErr: ErrInvalidInput},
		{name: "invalid week start", request: contracts.GetParticipantCalendarRequest{ParticipantID: "A1001", Year: 2026, Month: 10, WeekStart: calendar.WeekStart(2), AsOf: "2026-10-21"}, wantErr: ErrInvalidInput},
		{name: "malformed as-of date", request: contracts.GetParticipantCalendarRequest{ParticipantID: "A1001", Year: 2026, Month: 10, AsOf: "not-a-date"}, wantErr: ErrInvalidInput},
		{name: "impossible as-of date", request: contracts.GetParticipantCalendarRequest{ParticipantID: "A1001", Year: 2026, Month: 10, AsOf: "2026-02-30"}, wantErr: ErrInvalidInput},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := svc.GetParticipantCalendar(tc.request)
			if err == nil {
				t.Fatal("GetParticipantCalendar() error = nil, want error")
			}
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("error = %v, want errors.Is(_, %v)", err, tc.wantErr)
			}
		})
	}
}

func seedParticipant(data loader.SeedData, id string) (entities.Participant, bool) {
	for _, participant := range data.Participants {
		if participant.ParticipantID == id {
			return participant, true
		}
	}
	return entities.Participant{}, false
}

func seedRecordsFor(data loader.SeedData, participantID string) map[string]entities.DailyRecord {
	records := make(map[string]entities.DailyRecord)
	for _, record := range data.DailyRecords {
		if record.ParticipantID == participantID {
			records[record.Date] = record
		}
	}
	return records
}

func seedRecordFor(data loader.SeedData, participantID, date string) (entities.DailyRecord, bool) {
	for _, record := range data.DailyRecords {
		if record.ParticipantID == participantID && record.Date == date {
			return record, true
		}
	}
	return entities.DailyRecord{}, false
}

func calendarDayByDate(days []contracts.CalendarDayResponse, date string) (contracts.CalendarDayResponse, bool) {
	for _, day := range days {
		if day.Date == date {
			return day, true
		}
	}
	return contracts.CalendarDayResponse{}, false
}
