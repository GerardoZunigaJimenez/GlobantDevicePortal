package loader

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"GlobantDevicePortal/internal/entities"
)

func TestLoadSeed(t *testing.T) {
	dir := t.TempDir()
	writeSeedFile(t, dir, "participants.json", `[
		{"participantId":" P-100 ","deviceId":"DEV-100","site":"North","enrolledOn":"2026-01-02"},
		{"participantId":" P-101 ","deviceId":null,"site":"South","enrolledOn":"2026-02-03"},
		{"participantId":"  ","deviceId":"DEV-EMPTY","site":"West","enrolledOn":"2026-03-04"}
	]`)
	writeSeedFile(t, dir, "daily.json", `[
		{"participantId":" P-100 ","date":" 2026-10-21 ","wearHours":16.5,"syncCount":2},
		{"participantId":"P-101","date":"2026-10-20","wearHours":15.9,"syncCount":1},
		{"participantId":"  ","date":"2026-10-19","wearHours":4,"syncCount":1},
		{"participantId":"P-100","date":"   ","wearHours":0,"syncCount":0}
	]`)

	got, err := LoadSeed(dir)
	if err != nil {
		t.Fatalf("LoadSeed() returned an unexpected error: %v", err)
	}
	deviceID := "DEV-100"
	want := SeedData{
		Participants: []entities.Participant{
			{ParticipantID: "P-100", DeviceID: &deviceID, Site: "North", EnrolledOn: "2026-01-02"},
			{ParticipantID: "P-101", DeviceID: nil, Site: "South", EnrolledOn: "2026-02-03"},
		},
		DailyRecords: []entities.DailyRecord{
			{ParticipantID: "P-100", Date: "2026-10-21", WearHours: 16.5, SyncCount: 2},
			{ParticipantID: "P-101", Date: "2026-10-20", WearHours: 15.9, SyncCount: 1},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LoadSeed() = %#v, want %#v", got, want)
	}
}

func TestLoadSeedErrors(t *testing.T) {
	tests := []struct {
		name                 string
		participantsContents string
		dailyContents        string
		wantError            string
	}{
		{
			name:          "missing participants file",
			dailyContents: `[]`,
			wantError:     "read participants seed file",
		},
		{
			name:                 "missing daily file",
			participantsContents: `[]`,
			wantError:            "read daily seed file",
		},
		{
			name:                 "malformed participants JSON",
			participantsContents: `{`,
			dailyContents:        `[]`,
			wantError:            "parse participants.json",
		},
		{
			name:                 "malformed daily JSON",
			participantsContents: `[]`,
			dailyContents:        `{`,
			wantError:            "parse daily.json",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			if test.participantsContents != "" {
				writeSeedFile(t, dir, "participants.json", test.participantsContents)
			}
			if test.dailyContents != "" {
				writeSeedFile(t, dir, "daily.json", test.dailyContents)
			}

			if _, err := LoadSeed(dir); err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("LoadSeed() error = %v, want error containing %q", err, test.wantError)
			}
		})
	}
}

func writeSeedFile(t *testing.T, dir, name, contents string) {
	t.Helper()

	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("WriteFile(%q) returned an unexpected error: %v", path, err)
	}
}
