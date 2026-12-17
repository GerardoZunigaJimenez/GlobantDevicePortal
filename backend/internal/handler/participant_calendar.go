package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"GlobantDevicePortal/internal/calendar"
	"GlobantDevicePortal/internal/contracts"
	"GlobantDevicePortal/internal/service"
)

type ParticipantCalendarHandler interface {
	GetParticipantCalendar(w http.ResponseWriter, r *http.Request)
}

type participantCalendarHandler struct {
	participantCalendar service.ParticipantCalendar
	asOf                string
}

func NewParticipantCalendarHandler(
	participantCalendar service.ParticipantCalendar,
	asOf string,
) ParticipantCalendarHandler {
	return &participantCalendarHandler{
		participantCalendar: participantCalendar,
		asOf:                asOf,
	}
}

func (h *participantCalendarHandler) GetParticipantCalendar(w http.ResponseWriter, r *http.Request) {
	req, err := parseCalendarQuery(r, h.asOf)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	resp, err := h.participantCalendar.GetParticipantCalendar(req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrParticipantNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, service.ErrInvalidInput):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

func parseCalendarQuery(r *http.Request, asOf string) (contracts.GetParticipantCalendarRequest, error) {
	q := r.URL.Query()

	participantID := strings.TrimSpace(r.PathValue("participantId"))
	if participantID == "" {
		return contracts.GetParticipantCalendarRequest{}, errors.New("participantId is required")
	}

	rawMonth := strings.TrimSpace(q.Get("month"))
	if rawMonth == "" {
		return contracts.GetParticipantCalendarRequest{}, errors.New("month is required")
	}
	monthDate, err := time.Parse("2006-01", rawMonth)
	if err != nil || len(rawMonth) != len("2006-01") || monthDate.Format("2006-01") != rawMonth || monthDate.Year() <= 0 {
		return contracts.GetParticipantCalendarRequest{}, errors.New("invalid month: expected YYYY-MM")
	}

	weekStart := calendar.SundayStart
	if rawWS := strings.TrimSpace(q.Get("weekStart")); rawWS != "" {
		ws, err := strconv.Atoi(rawWS)
		if err != nil {
			return contracts.GetParticipantCalendarRequest{}, errors.New("invalid weekStart")
		}
		candidate := calendar.WeekStart(ws)
		if candidate != calendar.SundayStart && candidate != calendar.MondayStart {
			return contracts.GetParticipantCalendarRequest{}, errors.New("invalid weekStart: unsupported layout")
		}
		weekStart = candidate
	}

	return contracts.GetParticipantCalendarRequest{
		ParticipantID: participantID,
		Year:          monthDate.Year(),
		Month:         int(monthDate.Month()),
		WeekStart:     weekStart,
		AsOf:          asOf,
	}, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
