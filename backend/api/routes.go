package api

import (
	"encoding/json"
	"net/http"
	"strings"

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

	return withCORS(withJSONContentType(mux))
}

func withPrefix(mux *http.ServeMux, prefix string) func(method, subPath string, fn http.HandlerFunc) {
	return func(method, subPath string, fn http.HandlerFunc) {
		mux.HandleFunc(method+" "+prefix+subPath, fn)
	}
}

func withJSONContentType(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		response := &muxErrorResponseWriter{ResponseWriter: w}
		next.ServeHTTP(response, r)
		response.finish()
	})
}

type muxErrorResponseWriter struct {
	http.ResponseWriter
	status int
	body   strings.Builder
}

func (w *muxErrorResponseWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	if status != http.StatusNotFound && status != http.StatusMethodNotAllowed {
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *muxErrorResponseWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	if w.status == http.StatusNotFound || w.status == http.StatusMethodNotAllowed {
		return w.body.Write(body)
	}
	return w.ResponseWriter.Write(body)
}

func (w *muxErrorResponseWriter) finish() {
	if w.status != http.StatusNotFound && w.status != http.StatusMethodNotAllowed {
		return
	}

	body := w.body.String()
	if (w.status == http.StatusNotFound && body != "404 page not found\n") ||
		(w.status == http.StatusMethodNotAllowed && body != "Method Not Allowed\n") {
		w.ResponseWriter.WriteHeader(w.status)
		_, _ = w.ResponseWriter.Write([]byte(body))
		return
	}

	encoded, err := json.Marshal(map[string]string{"error": strings.TrimSpace(body)})
	if err != nil {
		w.ResponseWriter.WriteHeader(w.status)
		_, _ = w.ResponseWriter.Write([]byte(body))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.ResponseWriter.WriteHeader(w.status)
	_, _ = w.ResponseWriter.Write(encoded)
	_, _ = w.ResponseWriter.Write([]byte("\n"))
}
