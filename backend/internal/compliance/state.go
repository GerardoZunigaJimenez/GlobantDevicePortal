package compliance

import (
	"fmt"
	"time"
)

const (
	DateLayout   = "2006-01-02"
	MinWearHours = 16.0
	MinSyncCount = 1
)

type DayState string

const (
	StateFuture        DayState = "FUTURE"
	StateNoActivity    DayState = "NO_ACTIVITY"
	StateWaitingToSync DayState = "WAITING_TO_SYNC"
	StateMet           DayState = "MET"
	StateUnmet         DayState = "UNMET"
)

type EvaluationInput struct {
	Date      string // Local calendar date: YYYY-MM-DD
	AsOf      string // Reference "today" date: YYYY-MM-DD
	WearHours float64
	SyncCount int
}

type EvaluationResult struct {
	State   DayState
	WearMet bool
	SyncMet bool
}

// EvaluateDay computes the day compliance state using strict precedence rules
// over plain local calendar dates (YYYY-MM-DD) without time zone math.
func EvaluateDay(in EvaluationInput) (EvaluationResult, error) {
	dayDate, err := time.Parse(DateLayout, in.Date)
	if err != nil {
		return EvaluationResult{}, fmt.Errorf("invalid date %q: %w", in.Date, err)
	}

	asOfDate, err := time.Parse(DateLayout, in.AsOf)
	if err != nil {
		return EvaluationResult{}, fmt.Errorf("invalid asOf %q: %w", in.AsOf, err)
	}

	wearMet := in.WearHours >= MinWearHours
	syncMet := in.SyncCount >= MinSyncCount

	var state DayState
	switch {
	case dayDate.After(asOfDate):
		state = StateFuture
	case in.WearHours == 0 && in.SyncCount == 0:
		state = StateNoActivity
	case dayDate.Equal(asOfDate) && in.WearHours > 0 && in.SyncCount == 0:
		state = StateWaitingToSync
	case wearMet && syncMet:
		state = StateMet
	default:
		state = StateUnmet
	}

	return EvaluationResult{
		State:   state,
		WearMet: wearMet,
		SyncMet: syncMet,
	}, nil
}
