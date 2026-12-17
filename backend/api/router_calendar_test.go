package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"GlobantDevicePortal/internal/calendar"
	"GlobantDevicePortal/internal/compliance"
	"GlobantDevicePortal/internal/contracts"
	"GlobantDevicePortal/internal/entities"
	"GlobantDevicePortal/internal/handler"
	"GlobantDevicePortal/internal/loader"
	"GlobantDevicePortal/internal/service"
	"GlobantDevicePortal/internal/storage"
)

const routerCalendarAsOf = "2026-10-21"

var routerCalendarMonthPattern = regexp.MustCompile(`^\d{4}-(0[1-9]|1[0-2])$`)

func newSeedBackedCalendarServer(t *testing.T) (*httptest.Server, loader.SeedData) {
	t.Helper()

	data, err := loader.LoadSeed("../../seed")
	if err != nil {
		t.Fatalf("load real seed data: %v", err)
	}
	if len(data.Participants) == 0 || len(data.DailyRecords) == 0 {
		t.Fatal("seed data must contain real participants and daily records")
	}
	repo := storage.NewSeedStore(data)
	calendarService := service.NewParticipantCalendar(repo)
	calendarHandler := handler.NewParticipantCalendarHandler(calendarService, routerCalendarAsOf)
	server := httptest.NewServer(newRouter(nil, calendarHandler))
	t.Cleanup(server.Close)
	return server, data
}

func TestCalendarRouterIntegration(t *testing.T) {
	t.Parallel()

	server, data := newSeedBackedCalendarServer(t)
	tests := []struct {
		name          string
		participantID string
		month         string
		weekStart     string
		wantLength    int
	}{
		{name: "seed path value and default Sunday", participantID: "A1001", month: "2026-10", wantLength: 35},
		{name: "explicit Monday query and zero-padded month", participantID: "A1010", month: "2026-01", weekStart: "1", wantLength: 35},
		{name: "explicit Monday with October seed records", participantID: "A1010", month: "2026-10", weekStart: "1", wantLength: 35},
		{name: "Sunday 28-day grid", participantID: "A1001", month: "2015-02", wantLength: 28},
		{name: "Sunday 42-day grid", participantID: "A1001", month: "2026-08", wantLength: 42},
		{name: "Monday 28-day grid", participantID: "A1001", month: "2021-02", weekStart: "1", wantLength: 28},
		{name: "Monday 42-day grid", participantID: "A1001", month: "2026-03", weekStart: "1", wantLength: 42},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			participant, ok := seededParticipant(data, tc.participantID)
			if !ok {
				t.Fatalf("seed participant %q not found", tc.participantID)
			}
			query := url.Values{"month": {tc.month}}
			weekStart := calendar.SundayStart
			if tc.weekStart != "" {
				query.Set("weekStart", tc.weekStart)
				weekStart = calendar.MondayStart
			}
			path := "/api/studies/alpha/participants/" + url.PathEscape(tc.participantID) + "/calendar?" + query.Encode()
			response, err := server.Client().Get(server.URL + path)
			if err != nil {
				t.Fatalf("GET %s: %v", path, err)
			}
			defer response.Body.Close()
			if response.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusOK)
			}
			if got := response.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}

			var got contracts.GetParticipantCalendarResponse
			if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
				t.Fatalf("decode calendar response: %v", err)
			}
			if got.ParticipantID != participant.ParticipantID || got.Site != participant.Site {
				t.Errorf("participant metadata = (%q, %q), want (%q, %q)", got.ParticipantID, got.Site, participant.ParticipantID, participant.Site)
			}
			if !routerCalendarMonthPattern.MatchString(got.Month) || got.Month != tc.month {
				t.Errorf("month = %q, want YYYY-MM %q", got.Month, tc.month)
			}
			if len(got.Days) != 28 && len(got.Days) != 35 && len(got.Days) != 42 {
				t.Fatalf("days length = %d, want 28, 35, or 42", len(got.Days))
			}
			if len(got.Days) != tc.wantLength {
				t.Fatalf("days length = %d, want %d", len(got.Days), tc.wantLength)
			}
			assertRouterCalendarDays(t, got.Days, data.DailyRecords, participant.ParticipantID, tc.month, weekStart)
		})
	}
}

func TestCalendarRouterErrorsAndPlaceholderSafety(t *testing.T) {
	t.Parallel()

	server, data := newSeedBackedCalendarServer(t)
	unknownID := "not-seeded"
	for _, participant := range data.Participants {
		if participant.ParticipantID == unknownID {
			t.Fatalf("unexpected participant ID %q in seed data", unknownID)
		}
	}

	tests := []struct {
		name         string
		method       string
		path         string
		wantStatus   int
		wantAllowGet bool
	}{
		{name: "invalid month", method: http.MethodGet, path: "/api/studies/alpha/participants/A1001/calendar?month=2026-4", wantStatus: http.StatusBadRequest},
		{name: "invalid week start", method: http.MethodGet, path: "/api/studies/alpha/participants/A1001/calendar?month=2026-10&weekStart=2", wantStatus: http.StatusBadRequest},
		{name: "unknown participant", method: http.MethodGet, path: "/api/studies/alpha/participants/" + unknownID + "/calendar?month=2026-10", wantStatus: http.StatusNotFound},
		{name: "unregistered path", method: http.MethodGet, path: "/api/studies/alpha/unregistered", wantStatus: http.StatusNotFound},
		{name: "placeholder participant route remains unregistered", method: http.MethodGet, path: "/api/studies/alpha/participants/A1001", wantStatus: http.StatusNotFound},
		{name: "unsupported method", method: http.MethodPost, path: "/api/studies/alpha/participants/A1001/calendar?month=2026-10", wantStatus: http.StatusMethodNotAllowed, wantAllowGet: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			request, err := http.NewRequest(tc.method, server.URL+tc.path, nil)
			if err != nil {
				t.Fatalf("create request: %v", err)
			}
			response, err := server.Client().Do(request)
			if err != nil {
				t.Fatalf("request %s %s: %v", tc.method, tc.path, err)
			}
			defer response.Body.Close()
			if response.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", response.StatusCode, tc.wantStatus)
			}
			if got := response.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if tc.wantAllowGet && !strings.Contains(response.Header.Get("Allow"), http.MethodGet) {
				t.Errorf("Allow = %q, want it to include GET", response.Header.Get("Allow"))
			}
			var body map[string]string
			if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
				t.Fatalf("decode JSON error body: %v", err)
			}
			if strings.TrimSpace(body["error"]) == "" {
				t.Errorf("JSON error body has no error message: %#v", body)
			}
			if tc.name == "invalid month" && body["error"] != "invalid month: expected YYYY-MM" {
				t.Errorf("error = %q, want invalid month validation message", body["error"])
			}
		})
	}

	// The nil placeholder handler is intentionally not registered; its presence
	// must not prevent the independently registered calendar route from working.
	t.Run("calendar route still works after placeholder lookup", func(t *testing.T) {
		response, err := server.Client().Get(server.URL + "/api/studies/alpha/participants/A1001/calendar?month=2026-10")
		if err != nil {
			t.Fatalf("GET calendar route: %v", err)
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("status = %d after placeholder lookup, want %d", response.StatusCode, http.StatusOK)
		}
	})
}

func assertRouterCalendarDays(t *testing.T, days []contracts.CalendarDayResponse, records []entities.DailyRecord, participantID, month string, weekStart calendar.WeekStart) {
	t.Helper()
	parsedMonth, err := time.Parse("2006-01", month)
	if err != nil {
		t.Fatalf("parse test month %q: %v", month, err)
	}
	grid, err := calendar.BuildMonthGrid(parsedMonth.Year(), int(parsedMonth.Month()), weekStart)
	if err != nil {
		t.Fatalf("BuildMonthGrid(%q, %d): %v", month, weekStart, err)
	}
	if len(days) != len(grid.Dates) {
		t.Fatalf("response contains %d days, grid has %d", len(days), len(grid.Dates))
	}

	byDate := make(map[string]entities.DailyRecord)
	for _, record := range records {
		if record.ParticipantID == participantID {
			byDate[record.Date] = record
		}
	}
	for i, day := range days {
		if day.Date != grid.Dates[i] {
			t.Errorf("day %d date = %q, want %q for weekStart %d", i, day.Date, grid.Dates[i], weekStart)
		}
		record := byDate[day.Date]
		result, err := compliance.EvaluateDay(compliance.EvaluationInput{
			Date:      day.Date,
			AsOf:      routerCalendarAsOf,
			WearHours: record.WearHours,
			SyncCount: record.SyncCount,
		})
		if err != nil {
			t.Fatalf("EvaluateDay(%q): %v", day.Date, err)
		}
		if day.Wear.Hours != record.WearHours || day.Wear.Met != result.WearMet {
			t.Errorf("day %d (%s) wear = %+v, want hours=%v met=%t", i, day.Date, day.Wear, record.WearHours, result.WearMet)
		}
		if day.Sync.Count != record.SyncCount || day.Sync.Met != result.SyncMet {
			t.Errorf("day %d (%s) sync = %+v, want count=%d met=%t", i, day.Date, day.Sync, record.SyncCount, result.SyncMet)
		}
		if day.State != result.State {
			t.Errorf("day %d (%s) state = %q, want %q", i, day.Date, day.State, result.State)
		}
	}

}

func seededParticipant(data loader.SeedData, id string) (entities.Participant, bool) {
	for _, participant := range data.Participants {
		if participant.ParticipantID == id {
			return participant, true
		}
	}
	return entities.Participant{}, false
}
