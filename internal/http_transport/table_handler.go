package httptransport

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"reservation/internal/domain"
)

type tableRepo interface {
	Create(ctx context.Context, t domain.Table) (domain.Table, error)
	ListByRestaurant(ctx context.Context, restaurantID int64) ([]domain.Table, error)
	ListAvailable(ctx context.Context, restaurantID int64, from, to time.Time, minCapacity int) ([]domain.Table, error)
}

type TableHandler struct {
	repo tableRepo
}

func NewTableHandler(repo tableRepo) *TableHandler {
	return &TableHandler{repo: repo}
}

func (h *TableHandler) Create(w http.ResponseWriter, r *http.Request) {
	restaurantID, err := strconv.ParseInt(pathParam(r, "id"), 10, 64)
	if err != nil || restaurantID <= 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid id"})
		return
	}

	var req createTableRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, errInvalidBody)
		return
	}

	tbl, err := domain.NewTable(restaurantID, req.Number, req.Capacity)
	if err != nil {
		writeError(w, err)
		return
	}

	created, err := h.repo.Create(r.Context(), tbl)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toTableResponse(created))
}

func (h *TableHandler) ListByRestaurant(w http.ResponseWriter, r *http.Request) {
	restaurantID, err := strconv.ParseInt(pathParam(r, "id"), 10, 64)
	if err != nil || restaurantID <= 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid id"})
		return
	}

	tables, err := h.repo.ListByRestaurant(r.Context(), restaurantID)
	if err != nil {
		writeError(w, err)
		return
	}

	resp := make([]tableResponse, 0, len(tables))
	for _, t := range tables {
		resp = append(resp, toTableResponse(t))
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *TableHandler) Availability(w http.ResponseWriter, r *http.Request) {
	restaurantID, err := strconv.ParseInt(pathParam(r, "id"), 10, 64)
	if err != nil || restaurantID <= 0 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "invalid id", Code: "bad_request"})
		return
	}
	q := r.URL.Query()
	startsAt, err := time.Parse(time.RFC3339, q.Get("starts_at"))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "starts_at is required, RFC 3339", Code: "bad_request"})
		return
	}
	guests := 1
	if v := q.Get("guests"); v != "" {
		guests, err = strconv.Atoi(v)
		if err != nil || guests <= 0 {
			writeError(w, domain.ErrGuestAmountInvalid)
			return
		}
	}

	tables, err := h.repo.ListAvailable(r.Context(), restaurantID, startsAt, startsAt.Add(domain.ReservationDuration), guests)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]tableResponse, 0, len(tables))
	for _, t := range tables {
		out = append(out, toTableResponse(t))
	}
	writeJSON(w, http.StatusOK, out)
}
