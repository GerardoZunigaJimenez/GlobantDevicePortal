package api

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"GlobantDevicePortal/internal/entities"
	"GlobantDevicePortal/internal/handler"
	"GlobantDevicePortal/internal/loader"
	"GlobantDevicePortal/internal/service"
	"GlobantDevicePortal/internal/storage"
)

const calendarAsOf = "2026-10-21"

type calendarHTTPResponse struct {
	ParticipantID *string `json:"participantId"`
	Site          *string `json:"site"`
	Month         *string `json:"month"`
	Days          []struct {
		Date  *string `json:"date"`
		State *string `json:"state"`
		Wear  *struct {
			Hours *float64 `json:"hours"`
			Met   *bool    `json:"met"`
		} `json:"wear"`
		Sync *struct {
			Count *int  `json:"count"`
			Met   *bool `json:"met"`
		} `json:"sync"`
	} `json:"days"`
}

func calendarTestServer(t *testing.T) (*httptest.Server, loader.SeedData) {
	t.Helper()
	data, err := loader.LoadSeed("../../seed")
	if err != nil {
		t.Fatalf("load seed data: %v", err)
	}
	if len(data.Participants) == 0 || len(data.DailyRecords) == 0 {
		t.Fatal("seed data must contain participants and daily records")
	}
	repo := storage.NewSeedStore(data)
	calendarService := service.NewParticipantCalendar(repo)
	calendarHandler := handler.NewParticipantCalendarHandler(calendarService, calendarAsOf)
	server := httptest.NewServer(newRouter(nil, calendarHandler))
	t.Cleanup(server.Close)
	return server, data
}

func TestCalendarHTTPGridAndSeedData(t *testing.T) {
	t.Parallel()
	server, data := calendarTestServer(t)
	participants := make(map[string]entities.Participant, len(data.Participants))
	for _, participant := range data.Participants {
		participants[participant.ParticipantID] = participant
	}
	participant, ok := participants["A1001"]
	if !ok {
		t.Fatal("seed participant A1001 not found")
	}

	tests := []struct {
		name        string
		participant entities.Participant
		month       string
		weekStart   int
		wantLength  int
	}{
		{name: "requested October calendar", participant: participant, month: "2026-10", wantLength: 35},
		{name: "Sunday 28 day February", participant: participant, month: "2015-02", wantLength: 28},
		{name: "Sunday 35 day April", participant: participant, month: "2026-04", wantLength: 35},
		{name: "Sunday 42 day August", participant: participant, month: "2026-08", wantLength: 42},
		{name: "Monday 28 day February", participant: participant, month: "2021-02", weekStart: 1, wantLength: 28},
		{name: "Monday leap February", participant: participant, month: "2024-02", weekStart: 1, wantLength: 35},
	}

	const randomSeed int64 = 20261021
	rng := rand.New(rand.NewSource(randomSeed))
	for i := 0; i < 12; i++ {
		record := data.DailyRecords[rng.Intn(len(data.DailyRecords))]
		selected, exists := participants[record.ParticipantID]
		if !exists {
			t.Fatalf("seed %d selected record for unknown participant %q", randomSeed, record.ParticipantID)
		}
		date, err := time.Parse("2006-01-02", record.Date)
		if err != nil {
			t.Fatalf("seed %d selected invalid record date %q: %v", randomSeed, record.Date, err)
		}
		tests = append(tests, struct {
			name        string
			participant entities.Participant
			month       string
			weekStart   int
			wantLength  int
		}{
			name:        fmt.Sprintf("seed %d selection %02d %s %s", randomSeed, i, selected.ParticipantID, date.Format("2006-01")),
			participant: selected,
			month:       date.Format("2006-01"),
			weekStart:   rng.Intn(2),
		})
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			query := url.Values{"month": {tc.month}}
			if tc.weekStart != 0 {
				query.Set("weekStart", "1")
			}
			path := "/api/studies/alpha/participants/" + url.PathEscape(tc.participant.ParticipantID) + "/calendar?" + query.Encode()
			response, err := server.Client().Get(server.URL + path)
			if err != nil {
				t.Fatalf("GET calendar: %v", err)
			}
			defer response.Body.Close()
			if response.StatusCode != http.StatusOK {
				t.Fatalf("status = %d, want 200", response.StatusCode)
			}
			if got := response.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			var got calendarHTTPResponse
			if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
				t.Fatalf("decode calendar response: %v", err)
			}
			assertCalendarResponse(t, got, tc.participant, tc.month, tc.weekStart, tc.wantLength, data.DailyRecords)
		})
	}
}

func assertCalendarResponse(t *testing.T, got calendarHTTPResponse, participant entities.Participant, month string, weekStart, wantLength int, records []entities.DailyRecord) {
	t.Helper()
	if got.ParticipantID == nil || got.Site == nil || got.Month == nil {
		t.Fatalf("missing or null calendar metadata: %+v", got)
	}
	if *got.ParticipantID != participant.ParticipantID || *got.Site != participant.Site {
		t.Errorf("participant metadata = (%q, %q), want (%q, %q)", *got.ParticipantID, *got.Site, participant.ParticipantID, participant.Site)
	}
	firstOfMonth, err := time.Parse("2006-01", month)
	if err != nil {
		t.Fatalf("parse test month %q: %v", month, err)
	}
	if *got.Month != month {
		t.Errorf("month = %q, want %q", *got.Month, month)
	}
	if len(got.Days) != 28 && len(got.Days) != 35 && len(got.Days) != 42 {
		t.Fatalf("grid length = %d, want 28, 35, or 42", len(got.Days))
	}
	if wantLength != 0 && len(got.Days) != wantLength {
		t.Errorf("grid length = %d, want %d", len(got.Days), wantLength)
	}
	first := firstOfMonth.AddDate(0, 0, -(int(firstOfMonth.Weekday())-weekStart+7)%7)
	lastOfMonth := firstOfMonth.AddDate(0, 1, -1)
	last := lastOfMonth.AddDate(0, 0, 6-(int(lastOfMonth.Weekday())-weekStart+7)%7)
	if len(got.Days) != int(last.Sub(first).Hours()/24)+1 {
		t.Errorf("grid does not cover exactly %s through %s", first.Format("2006-01-02"), last.Format("2006-01-02"))
	}
	byDate := make(map[string]entities.DailyRecord)
	for _, record := range records {
		if record.ParticipantID == participant.ParticipantID {
			byDate[record.Date] = record
		}
	}
	for i, day := range got.Days {
		if day.Date == nil || day.Wear == nil || day.Wear.Hours == nil || day.Wear.Met == nil || day.Sync == nil || day.Sync.Count == nil || day.Sync.Met == nil || day.State == nil {
			t.Errorf("day %d is missing a required field: %+v", i, day)
			continue
		}
		wantDate := first.AddDate(0, 0, i).Format("2006-01-02")
		if *day.Date != wantDate {
			t.Errorf("day %d date = %q, want %q", i, *day.Date, wantDate)
		}
		record := byDate[wantDate]
		if *day.Wear.Hours != record.WearHours || *day.Sync.Count != record.SyncCount {
			t.Errorf("%s activity = (%v, %d), want (%v, %d)", wantDate, *day.Wear.Hours, *day.Sync.Count, record.WearHours, record.SyncCount)
		}
		if *day.Wear.Met != (record.WearHours >= 16) || *day.Sync.Met != (record.SyncCount >= 1) {
			t.Errorf("%s threshold flags = (%t, %t), activity = (%v, %d)", wantDate, *day.Wear.Met, *day.Sync.Met, record.WearHours, record.SyncCount)
		}
		wantState := "UNMET"
		switch {
		case wantDate > calendarAsOf:
			wantState = "FUTURE"
		case record.WearHours == 0 && record.SyncCount == 0:
			wantState = "NO_ACTIVITY"
		case wantDate == calendarAsOf && record.WearHours > 0 && record.SyncCount == 0:
			wantState = "WAITING_TO_SYNC"
		case record.WearHours >= 16 && record.SyncCount >= 1:
			wantState = "MET"
		}
		switch *day.State {
		case "MET", "UNMET", "NO_ACTIVITY", "WAITING_TO_SYNC", "FUTURE":
		default:
			t.Errorf("%s state = %q, not a valid state", wantDate, *day.State)
		}
		if *day.State != wantState {
			t.Errorf("%s state = %q, want %q", wantDate, *day.State, wantState)
		}
	}
}

func TestCalendarHTTPErrors(t *testing.T) {
	t.Parallel()
	server, data := calendarTestServer(t)
	participantID := data.Participants[0].ParticipantID
	unknownID := "unknown-participant"
	for _, participant := range data.Participants {
		if participant.ParticipantID == unknownID {
			t.Fatalf("unexpected participant ID %q in seed data", unknownID)
		}
	}
	tests := []struct {
		name        string
		participant string
		query       string
		wantStatus  int
	}{
		{name: "unknown participant", participant: unknownID, query: "month=2026-10", wantStatus: http.StatusNotFound},
		{name: "missing month", participant: participantID, wantStatus: http.StatusBadRequest},
		{name: "empty month", participant: participantID, query: "month=", wantStatus: http.StatusBadRequest},
		{name: "month above range", participant: participantID, query: "month=2026-13", wantStatus: http.StatusBadRequest},
		{name: "month below range", participant: participantID, query: "month=2026-00", wantStatus: http.StatusBadRequest},
		{name: "single digit month", participant: participantID, query: "month=2026-1", wantStatus: http.StatusBadRequest},
		{name: "named month", participant: participantID, query: "month=oct-2026", wantStatus: http.StatusBadRequest},
		{name: "slash separator", participant: participantID, query: "month=2026%2F10", wantStatus: http.StatusBadRequest},
		{name: "whitespace surrounding month", participant: participantID, query: "month=%202026-10%20", wantStatus: http.StatusBadRequest},
		{name: "day appended to month", participant: participantID, query: "month=2026-10-01", wantStatus: http.StatusBadRequest},
		{name: "invalid weekStart number", participant: participantID, query: "month=2026-10&weekStart=2", wantStatus: http.StatusBadRequest},
		{name: "invalid weekStart text", participant: participantID, query: "month=2026-10&weekStart=Monday", wantStatus: http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			path := "/api/studies/alpha/participants/" + url.PathEscape(tc.participant) + "/calendar"
			if tc.query != "" {
				path += "?" + tc.query
			}
			response, err := server.Client().Get(server.URL + path)
			if err != nil {
				t.Fatalf("GET calendar: %v", err)
			}
			defer response.Body.Close()
			if response.StatusCode != tc.wantStatus {
				t.Fatalf("status = %d, want %d", response.StatusCode, tc.wantStatus)
			}
			if got := response.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			var body map[string]json.RawMessage
			if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
				t.Fatalf("decode JSON error: %v", err)
			}
			var message string
			if len(body) != 1 || json.Unmarshal(body["error"], &message) != nil || strings.TrimSpace(message) == "" {
				t.Errorf("error response = %v, want an object with a nonempty error string", body)
			}
		})
	}
}
