package compliance

import "testing"

func TestEvaluateDay(t *testing.T) {
	tests := []struct {
		name  string
		input EvaluationInput
		want  EvaluationResult
	}{
		{
			name:  "future takes precedence over met thresholds",
			input: EvaluationInput{Date: "2026-10-22", AsOf: "2026-10-21", WearHours: 16, SyncCount: 1},
			want:  EvaluationResult{State: StateFuture, WearMet: true, SyncMet: true},
		},
		{
			name:  "future takes precedence over no activity",
			input: EvaluationInput{Date: "2026-10-22", AsOf: "2026-10-21", WearHours: 0, SyncCount: 0},
			want:  EvaluationResult{State: StateFuture, WearMet: false, SyncMet: false},
		},
		{
			name:  "no activity",
			input: EvaluationInput{Date: "2026-10-20", AsOf: "2026-10-21", WearHours: 0, SyncCount: 0},
			want:  EvaluationResult{State: StateNoActivity, WearMet: false, SyncMet: false},
		},
		{
			name:  "waiting to sync today",
			input: EvaluationInput{Date: "2026-10-21", AsOf: "2026-10-21", WearHours: 16, SyncCount: 0},
			want:  EvaluationResult{State: StateWaitingToSync, WearMet: true, SyncMet: false},
		},
		{
			name:  "met at exact wear threshold",
			input: EvaluationInput{Date: "2026-10-21", AsOf: "2026-10-21", WearHours: 16, SyncCount: 1},
			want:  EvaluationResult{State: StateMet, WearMet: true, SyncMet: true},
		},
		{
			name:  "unmet just below wear threshold",
			input: EvaluationInput{Date: "2026-10-21", AsOf: "2026-10-21", WearHours: 15.9, SyncCount: 1},
			want:  EvaluationResult{State: StateUnmet, WearMet: false, SyncMet: true},
		},
		{
			name:  "zero wear with sync is unmet",
			input: EvaluationInput{Date: "2026-10-21", AsOf: "2026-10-21", WearHours: 0, SyncCount: 1},
			want:  EvaluationResult{State: StateUnmet, WearMet: false, SyncMet: true},
		},
		{
			name:  "past activity without sync is unmet",
			input: EvaluationInput{Date: "2026-10-20", AsOf: "2026-10-21", WearHours: 1, SyncCount: 0},
			want:  EvaluationResult{State: StateUnmet, WearMet: false, SyncMet: false},
		},
		{
			name:  "past wear threshold without sync is unmet",
			input: EvaluationInput{Date: "2026-10-20", AsOf: "2026-10-21", WearHours: 16, SyncCount: 0},
			want:  EvaluationResult{State: StateUnmet, WearMet: true, SyncMet: false},
		},
		{
			name:  "sync met without enough wear is unmet",
			input: EvaluationInput{Date: "2026-10-21", AsOf: "2026-10-21", WearHours: 4, SyncCount: 1},
			want:  EvaluationResult{State: StateUnmet, WearMet: false, SyncMet: true},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := EvaluateDay(test.input)
			if err != nil {
				t.Fatalf("EvaluateDay() returned an unexpected error: %v", err)
			}
			if got != test.want {
				t.Errorf("EvaluateDay() = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestEvaluateDayInvalidDates(t *testing.T) {
	tests := []struct {
		name  string
		input EvaluationInput
	}{
		{
			name:  "invalid date",
			input: EvaluationInput{Date: "2026/10/21", AsOf: "2026-10-21"},
		},
		{
			name:  "invalid reference date",
			input: EvaluationInput{Date: "2026-10-21", AsOf: "not-a-date"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := EvaluateDay(test.input); err == nil {
				t.Fatalf("EvaluateDay(%+v) returned no error for an invalid calendar date", test.input)
			}
		})
	}
}
