package metrics

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

func HTTPMetricsMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			rctx := chi.RouteContext(r.Context())
			routePattern := rctx.RoutePattern()
			if routePattern == "" {
				routePattern = r.URL.Path
			}

			IncrementInFlight(r.Method, routePattern)
			defer DecrementInFlight(r.Method, routePattern)

			wrapped := &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}

			next.ServeHTTP(wrapped, r)

			duration := time.Since(start)
			RecordHTTPRequest(r.Method, routePattern, wrapped.statusCode, duration)
		})
	}
}

type responseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
