package service_test

import (
	"errors"
	"fmt"
	"testing"

	"GlobantDevicePortal/internal/calendar"
	"GlobantDevicePortal/internal/compliance"
	"GlobantDevicePortal/internal/contracts"
	"GlobantDevicePortal/internal/entities"
	"GlobantDevicePortal/internal/service"
)

type calendarRepository struct {
	participants map[string]entities.Participant
	records      map[string]entities.DailyRecord
}

func (r calendarRepository) GetParticipant(id string) (entities.Participant, bool) {
	participant, ok := r.participants[id]
	return participant, ok
}

func (r calendarRepository) GetDailyRecord(participantID, date string) (entities.DailyRecord, bool) {
	record, ok := r.records[participantID+"/"+date]
	return record, ok
}

func TestGetParticipantCalendarResponseContract(t *testing.T) {
	t.Parallel()

	participant := entities.Participant{ParticipantID: "p1", Site: "alpha"}
	repo := calendarRepository{
		participants: map[string]entities.Participant{"p1": participant},
		records: map[string]entities.DailyRecord{
			"p1/2026-10-14": {ParticipantID: "p1", Date: "2026-10-14", WearHours: 16, SyncCount: 1},
			"p1/2026-10-13": {ParticipantID: "p1", Date: "2026-10-13", WearHours: 15.5, SyncCount: 1},
			"p1/2026-10-15": {ParticipantID: "p1", Date: "2026-10-15", WearHours: 4.25},
		},
	}
	svc := service.NewParticipantCalendar(repo)

	tests := []struct {
		name      string
		year      int
		month     int
		weekStart calendar.WeekStart
		wantMonth string
		wantDays  int
		wantFirst string
		wantLast  string
	}{
		{name: "zero-padded single digit month", year: 2026, month: 4, wantMonth: "2026-04", wantDays: 35, wantFirst: "2026-03-29", wantLast: "2026-05-02"},
		{name: "Sunday 35 day grid and compliance states", year: 2026, month: 10, wantMonth: "2026-10", wantDays: 35, wantFirst: "2026-09-27", wantLast: "2026-10-31"},
		{name: "Sunday 28 day grid", year: 2015, month: 2, wantMonth: "2015-02", wantDays: 28, wantFirst: "2015-02-01", wantLast: "2015-02-28"},
		{name: "Sunday 42 day grid", year: 2026, month: 8, wantMonth: "2026-08", wantDays: 42, wantFirst: "2026-07-26", wantLast: "2026-09-05"},
		{name: "Monday 28 day grid", year: 2021, month: 2, weekStart: calendar.MondayStart, wantMonth: "2021-02", wantDays: 28, wantFirst: "2021-02-01", wantLast: "2021-02-28"},
		{name: "Monday 35 day grid", year: 2024, month: 2, weekStart: calendar.MondayStart, wantMonth: "2024-02", wantDays: 35, wantFirst: "2024-01-29", wantLast: "2024-03-03"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := svc.GetParticipantCalendar(contracts.GetParticipantCalendarRequest{
				ParticipantID: " p1 ",
				Year:          tc.year,
				Month:         tc.month,
				WeekStart:     tc.weekStart,
				AsOf:          "2026-10-15",
			})
			if err != nil {
				t.Fatalf("GetParticipantCalendar() error = %v", err)
			}
			if got.ParticipantID != participant.ParticipantID || got.Site != participant.Site || got.Month != tc.wantMonth {
				t.Errorf("metadata = (%q, %q, %q), want (%q, %q, %q)", got.ParticipantID, got.Site, got.Month, participant.ParticipantID, participant.Site, tc.wantMonth)
			}
			if len(got.Days) != tc.wantDays {
				t.Fatalf("days length = %d, want %d", len(got.Days), tc.wantDays)
			}
			if got.Days[0].Date != tc.wantFirst || got.Days[len(got.Days)-1].Date != tc.wantLast {
				t.Errorf("grid bounds = %s..%s, want %s..%s", got.Days[0].Date, got.Days[len(got.Days)-1].Date, tc.wantFirst, tc.wantLast)
			}
			if tc.year == 2026 && tc.month == 10 {
				wantStates := map[string]compliance.DayState{
					"2026-10-12": compliance.StateNoActivity,
					"2026-10-13": compliance.StateUnmet,
					"2026-10-14": compliance.StateMet,
					"2026-10-15": compliance.StateWaitingToSync,
					"2026-10-16": compliance.StateFuture,
				}
				for _, day := range got.Days {
					if wantState, ok := wantStates[day.Date]; ok && day.State != wantState {
						t.Errorf("%s state = %q, want %q", day.Date, day.State, wantState)
					}
				}
				if day := findCalendarDay(t, got.Days, "2026-10-14"); day.Wear.Hours != 16 || !day.Wear.Met || day.Sync.Count != 1 || !day.Sync.Met {
					t.Errorf("MET day metrics = wear %+v sync %+v", day.Wear, day.Sync)
				}
				if day := findCalendarDay(t, got.Days, "2026-10-13"); day.Wear.Hours != 15.5 || day.Wear.Met || day.Sync.Count != 1 || !day.Sync.Met {
					t.Errorf("UNMET day metrics = wear %+v sync %+v", day.Wear, day.Sync)
				}
				if day := findCalendarDay(t, got.Days, "2026-10-15"); day.Wear.Hours != 4.25 || day.Wear.Met || day.Sync.Count != 0 || day.Sync.Met {
					t.Errorf("WAITING_TO_SYNC day metrics = wear %+v sync %+v", day.Wear, day.Sync)
				}
			}
		})
	}
}

func findCalendarDay(t *testing.T, days []contracts.CalendarDayResponse, date string) contracts.CalendarDayResponse {
	t.Helper()
	for _, day := range days {
		if day.Date == date {
			return day
		}
	}
	t.Fatalf("calendar day %s not found", date)
	return contracts.CalendarDayResponse{}
}

func TestGetParticipantCalendarErrors(t *testing.T) {
	t.Parallel()

	repo := calendarRepository{participants: map[string]entities.Participant{"p1": {ParticipantID: "p1", Site: "alpha"}}}
	svc := service.NewParticipantCalendar(repo)
	tests := []struct {
		name        string
		request     contracts.GetParticipantCalendarRequest
		wantErr     error
		wantMessage string
	}{
		{name: "unknown participant", request: contracts.GetParticipantCalendarRequest{ParticipantID: "missing", Year: 2026, Month: 10, AsOf: "2026-10-15"}, wantErr: service.ErrParticipantNotFound, wantMessage: "participant not found: missing"},
		{name: "empty participant ID", request: contracts.GetParticipantCalendarRequest{Year: 2026, Month: 10, AsOf: "2026-10-15"}, wantErr: service.ErrInvalidInput, wantMessage: "invalid participant calendar input: participantId is required"},
		{name: "invalid month", request: contracts.GetParticipantCalendarRequest{ParticipantID: "p1", Year: 2026, Month: 13, AsOf: "2026-10-15"}, wantErr: service.ErrInvalidInput, wantMessage: "invalid participant calendar input: invalid month 13: must be between 1 and 12"},
		{name: "invalid week start", request: contracts.GetParticipantCalendarRequest{ParticipantID: "p1", Year: 2026, Month: 10, WeekStart: calendar.WeekStart(2), AsOf: "2026-10-15"}, wantErr: service.ErrInvalidInput, wantMessage: "invalid participant calendar input: invalid weekStart 2"},
		{name: "invalid as of date", request: contracts.GetParticipantCalendarRequest{ParticipantID: "p1", Year: 2026, Month: 10, AsOf: "not-a-date"}, wantErr: service.ErrInvalidInput, wantMessage: "invalid participant calendar input: evaluate date 2026-09-27: invalid asOf \"not-a-date\": parsing time \"not-a-date\" as \"2006-01-02\": cannot parse \"not-a-date\" as \"2006\""},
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
			if got := fmt.Sprint(err); got != tc.wantMessage {
				t.Errorf("error = %q, want %q", got, tc.wantMessage)
			}
		})
	}
}
