package httptransport

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Deps struct {
	Restaurant *RestaurantHandler
	Table      *TableHandler
	Guest      *GuestHandler
	Booking    *BookingHandler

	Ready func(ctx context.Context) error
}

func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(accessLog)
	r.Use(middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		if d.Ready != nil {
			if err := d.Ready(req.Context()); err != nil {
				writeJSON(w, http.StatusServiceUnavailable, errorResponse{Error: "not ready", Code: "not_ready"})
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
	})

	r.Post("/api/v1/restaurants", d.Restaurant.Create)
	r.Get("/api/v1/restaurants/{id}", d.Restaurant.GetByID)
	r.Post("/api/v1/restaurants/{id}/tables", d.Table.Create)
	r.Get("/api/v1/restaurants/{id}/tables", d.Table.ListByRestaurant)

	r.Get("/api/v1/restaurants/{id}/availability", d.Table.Availability)

	r.Post("/api/v1/guests", d.Guest.Create)
	r.Get("/api/v1/guests/by-phone", d.Guest.GetByPhone)
	r.Get("/api/v1/guests/{id}", d.Guest.GetByID)

	r.Get("/api/v1/bookings", d.Booking.List)
	r.Post("/api/v1/bookings", d.Booking.Create)
	r.Get("/api/v1/bookings/{id}", d.Booking.GetByID)
	r.Post("/api/v1/bookings/{id}/cancel", d.Booking.Cancel)

	return r
}

func NewServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		slog.InfoContext(r.Context(), "request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration", time.Since(start).String(),
			"request_id", middleware.GetReqID(r.Context()),
		)
	})
}
