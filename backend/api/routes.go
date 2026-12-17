package api

import (
	"net/http"

	"GlobantDevicePortal/internal/handler"
)

func newRouter(calendarHandler handler.ParticipantCalendarHandler) http.Handler {
	mux := http.NewServeMux()
	mux.
		mux.HandleFunc("GET /api/studies/alpha/participants/{participantId}/calendar", calendarHandler.GetParticipantCalendar)

	return withJSONContentType(mux)
}

func withJSONContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}
