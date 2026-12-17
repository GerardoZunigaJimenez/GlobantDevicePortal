package handler_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"GlobantDevicePortal/internal/calendar"
	"GlobantDevicePortal/internal/compliance"
	"GlobantDevicePortal/internal/contracts"
	"GlobantDevicePortal/internal/handler"
	"GlobantDevicePortal/internal/service"
)

type fakeParticipantCalendar struct {
	requests []contracts.GetParticipantCalendarRequest
	response contracts.GetParticipantCalendarResponse
	err      error
}

func (f *fakeParticipantCalendar) GetParticipantCalendar(req contracts.GetParticipantCalendarRequest) (contracts.GetParticipantCalendarResponse, error) {
	f.requests = append(f.requests, req)
	return f.response, f.err
}

func assertJSONResponse(t *testing.T, recorder *httptest.ResponseRecorder, status int, wantJSON string) {
	t.Helper()
	if recorder.Code != status {
		t.Errorf("status = %d, want %d", recorder.Code, status)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}
	var got, want any
	if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
		t.Fatalf("response body is not valid JSON: %v; body = %q", err, recorder.Body.String())
	}
	if err := json.Unmarshal([]byte(wantJSON), &want); err != nil {
		t.Fatalf("invalid expected JSON: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("JSON body = %s, want %s", recorder.Body.String(), wantJSON)
	}
}

func TestGetParticipantCalendarSuccess(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		id        string
		query     string
		wantID    string
		wantYear  int
		wantMonth int
		wantStart calendar.WeekStart
	}{
		{"default Sunday", "participant-1", "month=2026-04", "participant-1", 2026, 4, calendar.SundayStart},
		{"explicit Sunday", "participant-2", "month=2024-02&weekStart=0", "participant-2", 2024, 2, calendar.SundayStart},
		{"explicit Monday", "participant-3", "month=2026-12&weekStart=1", "participant-3", 2026, 12, calendar.MondayStart},
		{"trimmed ID and week start", "  participant-4\t", "month=2001-01&weekStart=%201%20&asOf=ignored", "participant-4", 2001, 1, calendar.MondayStart},
		{"empty week start defaults", "participant-5", "month=0001-01&weekStart=", "participant-5", 1, 1, calendar.SundayStart},
		{"whitespace week start defaults", "participant-6", "month=9999-12&weekStart=%20%20", "participant-6", 9999, 12, calendar.SundayStart},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeParticipantCalendar{response: contracts.GetParticipantCalendarResponse{
				ParticipantID: "returned-id",
				Site:          "site",
				Month:         "2024-02",
				Days: []contracts.CalendarDayResponse{{
					Date:  "2024-02-01",
					State: compliance.StateMet,
					Wear:  contracts.WearResponse{Hours: 16.5, Met: true},
					Sync:  contracts.SyncResponse{Count: 2, Met: true},
				}},
			}}
			req := httptest.NewRequest(http.MethodGet, "/participants/ignored/calendar?"+test.query, nil)
			req.SetPathValue("participantId", test.id)
			recorder := httptest.NewRecorder()
			handler.NewParticipantCalendarHandler(fake, "2026-04-15").GetParticipantCalendar(recorder, req)

			wantRequest := contracts.GetParticipantCalendarRequest{ParticipantID: test.wantID, Year: test.wantYear, Month: test.wantMonth, WeekStart: test.wantStart, AsOf: "2026-04-15"}
			if !reflect.DeepEqual(fake.requests, []contracts.GetParticipantCalendarRequest{wantRequest}) {
				t.Errorf("service requests = %#v, want exactly %#v", fake.requests, wantRequest)
			}
			assertJSONResponse(t, recorder, http.StatusOK, `{"participantId":"returned-id","site":"site","month":"2024-02","days":[{"date":"2024-02-01","state":"MET","wear":{"hours":16.5,"met":true},"sync":{"count":2,"met":true}}]}`)
		})
	}
}

func TestGetParticipantCalendarInvalidRequest(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		id        string
		setID     bool
		query     string
		wantError string
	}{
		{"missing ID", "", false, "month=2026-04", "participantId is required"},
		{"empty ID", "", true, "month=2026-04", "participantId is required"},
		{"whitespace ID", " \t ", true, "month=2026-04", "participantId is required"},
		{"ID validated first", "", false, "month=bad&weekStart=bad", "participantId is required"},
		{"missing month", "p1", true, "", "month is required"},
		{"empty month", "p1", true, "month=", "month is required"},
		{"whitespace month", "p1", true, "month=%20%20", "invalid month: expected YYYY-MM"},
		{"month surrounded by whitespace", "p1", true, "month=%202026-04%20", "invalid month: expected YYYY-MM"},
		{"month validated before week start", "p1", true, "month=bad&weekStart=bad", "invalid month: expected YYYY-MM"},
		{"non-numeric month", "p1", true, "month=abcd-ef", "invalid month: expected YYYY-MM"},
		{"missing month padding", "p1", true, "month=2026-4", "invalid month: expected YYYY-MM"},
		{"short year", "p1", true, "month=026-04", "invalid month: expected YYYY-MM"},
		{"wrong separator", "p1", true, "month=2026%2F04", "invalid month: expected YYYY-MM"},
		{"day included", "p1", true, "month=2026-04-01", "invalid month: expected YYYY-MM"},
		{"month below range", "p1", true, "month=2026-00", "invalid month: expected YYYY-MM"},
		{"month above range", "p1", true, "month=2026-13", "invalid month: expected YYYY-MM"},
		{"zero year", "p1", true, "month=0000-01", "invalid month: expected YYYY-MM"},
		{"non-numeric week start", "p1", true, "month=2026-04&weekStart=monday", "invalid weekStart"},
		{"fractional week start", "p1", true, "month=2026-04&weekStart=1.0", "invalid weekStart"},
		{"overflow week start", "p1", true, "month=2026-04&weekStart=99999999999999999999999", "invalid weekStart"},
		{"negative week start", "p1", true, "month=2026-04&weekStart=-1", "invalid weekStart: unsupported layout"},
		{"unsupported week start", "p1", true, "month=2026-04&weekStart=2", "invalid weekStart: unsupported layout"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeParticipantCalendar{}
			req := httptest.NewRequest(http.MethodGet, "/participants/ignored/calendar?"+test.query, nil)
			if test.setID {
				req.SetPathValue("participantId", test.id)
			}
			recorder := httptest.NewRecorder()
			handler.NewParticipantCalendarHandler(fake, "2026-04-15").GetParticipantCalendar(recorder, req)

			if len(fake.requests) != 0 {
				t.Errorf("service called on validation failure: %#v", fake.requests)
			}
			wantJSON, err := json.Marshal(map[string]string{"error": test.wantError})
			if err != nil {
				t.Fatal(err)
			}
			assertJSONResponse(t, recorder, http.StatusBadRequest, string(wantJSON))
		})
	}
}

func TestGetParticipantCalendarServiceErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		err       error
		status    int
		wantError string
	}{
		{"wrapped invalid input", fmt.Errorf("service context: %w", service.ErrInvalidInput), http.StatusBadRequest, "service context: invalid participant calendar input"},
		{"wrapped participant not found", fmt.Errorf("outer: %w", fmt.Errorf("participant p1: %w", service.ErrParticipantNotFound)), http.StatusNotFound, "outer: participant p1: participant not found"},
		{"unexpected error is hidden", fmt.Errorf("database secret: %w", errors.New("unavailable")), http.StatusInternalServerError, "internal server error"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			fake := &fakeParticipantCalendar{err: test.err}
			req := httptest.NewRequest(http.MethodGet, "/participants/ignored/calendar?month=2024-02&weekStart=1", nil)
			req.SetPathValue("participantId", " p1 ")
			recorder := httptest.NewRecorder()
			handler.NewParticipantCalendarHandler(fake, "2026-04-15").GetParticipantCalendar(recorder, req)

			wantRequest := contracts.GetParticipantCalendarRequest{ParticipantID: "p1", Year: 2024, Month: 2, WeekStart: calendar.MondayStart, AsOf: "2026-04-15"}
			if !reflect.DeepEqual(fake.requests, []contracts.GetParticipantCalendarRequest{wantRequest}) {
				t.Errorf("service requests = %#v, want exactly %#v", fake.requests, wantRequest)
			}
			wantJSON, err := json.Marshal(map[string]string{"error": test.wantError})
			if err != nil {
				t.Fatal(err)
			}
			assertJSONResponse(t, recorder, test.status, string(wantJSON))
		})
	}
}
