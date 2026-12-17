package service

import (
	"GlobantDevicePortal/internal/calendar"
	"GlobantDevicePortal/internal/compliance"
	"GlobantDevicePortal/internal/contracts"
	"GlobantDevicePortal/internal/storage"
	"fmt"
	"strings"
)

type ParticipantCalendar interface {
	GetParticipantCalendar(
		req contracts.GetParticipantCalendarRequest,
	) (contracts.GetParticipantCalendarResponse, error)
}

type participantCalendar struct {
	repo storage.Repository
}

func NewParticipantCalendar(repo storage.Repository) ParticipantCalendar {
	return &participantCalendar{repo: repo}
}

func (s *participantCalendar) GetParticipantCalendar(
	req contracts.GetParticipantCalendarRequest,
) (contracts.GetParticipantCalendarResponse, error) {
	participantID := strings.TrimSpace(req.ParticipantID)
	if participantID == "" {
		return contracts.GetParticipantCalendarResponse{}, fmt.Errorf("%w: participantId is required", ErrInvalidInput)
	}

	participant, ok := s.repo.GetParticipant(participantID)
	if !ok {
		return contracts.GetParticipantCalendarResponse{}, fmt.Errorf("%w: %s", ErrParticipantNotFound, participantID)
	}

	grid, err := calendar.BuildMonthGrid(req.Year, req.Month, req.WeekStart)
	if err != nil {
		return contracts.GetParticipantCalendarResponse{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}

	days := make([]contracts.CalendarDayResponse, 0, len(grid.Dates))
	for _, dateStr := range grid.Dates {
		var wearHours float64
		var syncCount int

		if rec, found := s.repo.GetDailyRecord(participantID, dateStr); found {
			wearHours = rec.WearHours
			syncCount = rec.SyncCount
		}

		eval, err := compliance.EvaluateDay(compliance.EvaluationInput{
			Date:      dateStr,
			AsOf:      req.AsOf,
			WearHours: wearHours,
			SyncCount: syncCount,
		})
		if err != nil {
			return contracts.GetParticipantCalendarResponse{}, fmt.Errorf("%w: evaluate date %s: %v", ErrInvalidInput, dateStr, err)
		}

		days = append(days, contracts.CalendarDayResponse{
			Date:  dateStr,
			State: eval.State,
			Wear: contracts.WearResponse{
				Hours: wearHours,
				Met:   eval.WearMet,
			},
			Sync: contracts.SyncResponse{
				Count: syncCount,
				Met:   eval.SyncMet,
			},
		})
	}

	return contracts.GetParticipantCalendarResponse{
		ParticipantID: participant.ParticipantID,
		Site:          participant.Site,
		Month:         fmt.Sprintf("%d-%02d", req.Year, req.Month),
		Days:          days,
	}, nil
}
