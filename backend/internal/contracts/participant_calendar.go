package contracts

import (
	"GlobantDevicePortal/internal/calendar"
	"GlobantDevicePortal/internal/compliance"
)

type GetParticipantCalendarRequest struct {
	ParticipantID string             `json:"participantId"`
	Year          int                `json:"year"`
	Month         int                `json:"month"`
	WeekStart     calendar.WeekStart `json:"weekStart"`
	AsOf          string             `json:"asOf"`
}

type GetParticipantCalendarResponse struct {
	ParticipantID string                `json:"participantId"`
	Site          string                `json:"site"`
	Month         string                `json:"month"`
	Days          []CalendarDayResponse `json:"days"`
}

type CalendarDayResponse struct {
	Date  string              `json:"date"`
	State compliance.DayState `json:"state"`
	Wear  WearResponse        `json:"wear"`
	Sync  SyncResponse        `json:"sync"`
}

type WearResponse struct {
	Hours float64 `json:"hours"`
	Met   bool    `json:"met"`
}

type SyncResponse struct {
	Count int  `json:"count"`
	Met   bool `json:"met"`
}
