package middlewares

import (
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"
)

type CustomResponseWriter struct {
	http.ResponseWriter
	StatusCode int
}

func (crw *CustomResponseWriter) WriteHeader(statusCode int) {
	crw.StatusCode = statusCode
	crw.ResponseWriter.WriteHeader(statusCode)
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		crw := &CustomResponseWriter{ResponseWriter: w, StatusCode: http.StatusOK}

		next.ServeHTTP(crw, r)

		log.WithFields(log.Fields{
			"method":     r.Method,
			"path":       r.URL.Path,
			"status":     crw.StatusCode,
			"latency_ns": time.Since(start).Nanoseconds(),
		}).Info("request details")

	})
}
