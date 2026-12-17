package api

import (
	"net/http"

	"GlobantDevicePortal/internal/handler"
)

const studyPrefix = "/api/studies/alpha"

func newRouter(
	participantHandler http.HandlerFunc,
	calendarHandler handler.ParticipantCalendarHandler,
) http.Handler {
	mux := http.NewServeMux()
	register := withPrefix(mux, studyPrefix)

	if participantHandler != nil {
		register("GET", "/participants/{participantId}", participantHandler)
	}
	register("GET", "/participants/{participantId}/calendar", calendarHandler.GetParticipantCalendar)

	return withJSONContentType(mux)
}

func withPrefix(mux *http.ServeMux, prefix string) func(method, subPath string, fn http.HandlerFunc) {
	return func(method, subPath string, fn http.HandlerFunc) {
		mux.HandleFunc(method+" "+prefix+subPath, fn)
	}
}

func withJSONContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		next.ServeHTTP(w, r)
	})
}
