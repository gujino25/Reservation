package httptransport

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"reservation/internal/domain"
)

type bookingService interface {
	Create(ctx context.Context, tableID, guestID int64, startsAt time.Time, guestsCount int) (domain.Reservation, error)
	GetByID(ctx context.Context, id int64) (domain.Reservation, error)
	Cancel(ctx context.Context, id int64) (domain.Reservation, error)
	List(ctx context.Context, f domain.BookingFilter) ([]domain.Reservation, error)
}

type BookingHandler struct {
	svc bookingService
}

func NewBookingHandler(svc bookingService) *BookingHandler {
	return &BookingHandler{svc: svc}
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createBookingRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, errInvalidBody)
		return
	}
	if req.TableID <= 0 || req.GuestID <= 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "table_id and guest_id are required"})
		return
	}

	booking, err := h.svc.Create(r.Context(), req.TableID, req.GuestID, req.StartsAt, req.GuestsCount)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toBookingResponse(booking))
}

func (h *BookingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(pathParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid id"})
		return
	}

	booking, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toBookingResponse(booking))
}

func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(pathParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid id"})
		return
	}

	booking, err := h.svc.Cancel(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toBookingResponse(booking))
}

func (h *BookingHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var f domain.BookingFilter
	for key, dst := range map[string]*int64{"guest_id": &f.GuestID, "restaurant_id": &f.RestaurantID, "table_id": &f.TableID} {
		if v := q.Get(key); v != "" {
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n <= 0 {
				writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid " + key, Code: "bad_request"})
				return
			}
			*dst = n
		}
	}
	for key, dst := range map[string]*time.Time{"from": &f.From, "to": &f.To} {
		if v := q.Get(key); v != "" {
			t, err := time.Parse(time.RFC3339, v)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid " + key + ", expected RFC 3339", Code: "bad_request"})
				return
			}
			*dst = t
		}
	}
	for key, dst := range map[string]*int{"limit": &f.Limit, "offset": &f.Offset} {
		if v := q.Get(key); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid " + key, Code: "bad_request"})
				return
			}
			*dst = n
		}
	}
	if s := q.Get("status"); s != "" {
		st := domain.ReservationStatus(s)
		switch st {
		case domain.ReservationStatusActive, domain.ReservationStatusCancelled, domain.ReservationStatusCompleted:
			f.Status = st
		default:
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid status", Code: "bad_request"})
			return
		}
	}

	list, err := h.svc.List(r.Context(), f)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]bookingResponse, 0, len(list))
	for _, b := range list {
		out = append(out, toBookingResponse(b))
	}
	writeJSON(w, http.StatusOK, out)
}
