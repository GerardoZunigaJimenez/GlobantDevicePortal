package contracts

import (
	"GlobantDevicePortal/internal/calendar"
	"GlobantDevicePortal/internal/compliance"
	"GlobantDevicePortal/internal/entities"
)

type GetParticipantCalendarRequest struct {
	ParticipantID string             `json:"participantId"`
	Year          int                `json:"year"`
	Month         int                `json:"month"`
	WeekStart     calendar.WeekStart `json:"weekStart"`
	AsOf          string             `json:"asOf"`
}

type GetParticipantCalendarResponse struct {
	Participant entities.Participant  `json:"participant"`
	Year        int                   `json:"year"`
	Month       int                   `json:"month"`
	WeekStart   calendar.WeekStart    `json:"weekStart"`
	Days        []CalendarDayResponse `json:"days"`
}

type CalendarDayResponse struct {
	Date      string              `json:"date"`
	WearHours float64             `json:"wearHours"`
	SyncCount int                 `json:"syncCount"`
	State     compliance.DayState `json:"state"`
	WearMet   bool                `json:"wearMet"`
	SyncMet   bool                `json:"syncMet"`
}
