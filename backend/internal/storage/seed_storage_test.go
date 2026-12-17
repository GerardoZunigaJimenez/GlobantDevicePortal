package storage

import (
	"reflect"
	"testing"

	"GlobantDevicePortal/internal/entities"
)

var _ Repository = (*SeedStore)(nil)

func TestGetParticipant(t *testing.T) {
	deviceID := "DEV-100"
	store := &SeedStore{
		participantsByID: map[string]entities.Participant{
			"P-100": {ParticipantID: "P-100", DeviceID: &deviceID, Site: "North", EnrolledOn: "2026-01-02"},
			"P-101": {ParticipantID: "P-101", DeviceID: nil, Site: "South", EnrolledOn: "2026-02-03"},
		},
	}
	tests := []struct {
		name   string
		id     string
		want   entities.Participant
		wantOK bool
	}{
		{
			name:   "found",
			id:     "P-100",
			want:   entities.Participant{ParticipantID: "P-100", DeviceID: &deviceID, Site: "North", EnrolledOn: "2026-01-02"},
			wantOK: true,
		},
		{
			name:   "not found",
			id:     "P-404",
			want:   entities.Participant{},
			wantOK: false,
		},
		{
			name:   "whitespace trimmed",
			id:     " P-100 ",
			want:   entities.Participant{ParticipantID: "P-100", DeviceID: &deviceID, Site: "North", EnrolledOn: "2026-01-02"},
			wantOK: true,
		},
		{
			name:   "nullable device ID",
			id:     "P-101",
			want:   entities.Participant{ParticipantID: "P-101", DeviceID: nil, Site: "South", EnrolledOn: "2026-02-03"},
			wantOK: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := store.GetParticipant(test.id)
			if ok != test.wantOK {
				t.Fatalf("GetParticipant(%q) found = %t, want %t", test.id, ok, test.wantOK)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("GetParticipant(%q) = %#v, want %#v", test.id, got, test.want)
			}
		})
	}
}

func TestGetDailyRecord(t *testing.T) {
	wantRecord := entities.DailyRecord{ParticipantID: "P-100", Date: "2026-10-21", WearHours: 16.5, SyncCount: 2}
	store := &SeedStore{
		dailyByParticipantAndDate: map[string]map[string]entities.DailyRecord{
			"P-100": {"2026-10-21": wantRecord},
		},
	}
	tests := []struct {
		name          string
		participantID string
		date          string
		want          entities.DailyRecord
		wantOK        bool
	}{
		{
			name:          "found",
			participantID: "P-100",
			date:          "2026-10-21",
			want:          wantRecord,
			wantOK:        true,
		},
		{
			name:          "missing participant",
			participantID: "P-404",
			date:          "2026-10-21",
			want:          entities.DailyRecord{},
			wantOK:        false,
		},
		{
			name:          "missing date",
			participantID: "P-100",
			date:          "2026-10-20",
			want:          entities.DailyRecord{},
			wantOK:        false,
		},
		{
			name:          "whitespace trimmed",
			participantID: " P-100 ",
			date:          " 2026-10-21 ",
			want:          wantRecord,
			wantOK:        true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := store.GetDailyRecord(test.participantID, test.date)
			if ok != test.wantOK {
				t.Fatalf("GetDailyRecord(%q, %q) found = %t, want %t", test.participantID, test.date, ok, test.wantOK)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("GetDailyRecord(%q, %q) = %#v, want %#v", test.participantID, test.date, got, test.want)
			}
		})
	}
}
