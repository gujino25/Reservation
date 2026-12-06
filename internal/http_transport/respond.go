package httptransport

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"reservation/internal/domain"
)

type errorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("unexpected data after JSON body")
		}
		return err
	}
	return nil
}

var errInvalidBody = errors.New("invalid request body")

var errorCodes = []struct {
	err    error
	status int
	code   string
}{
	{domain.ErrNotFound, http.StatusNotFound, "not_found"},
	{domain.ErrAlreadyExists, http.StatusConflict, "already_exists"},
	{domain.ErrTableBusy, http.StatusConflict, "table_busy"},
	{domain.ErrCapacityExceeded, http.StatusConflict, "capacity_exceeded"},
	{domain.ErrReservationAlreadyCancelled, http.StatusConflict, "already_cancelled"},
	{domain.ErrReservationAlreadyStarted, http.StatusConflict, "already_started"},
	{domain.ErrReservationTime, http.StatusBadRequest, "invalid_time"},
	{domain.ErrGuestAmountInvalid, http.StatusBadRequest, "invalid_guests_count"},
	{domain.ErrCapacityInvalid, http.StatusBadRequest, "invalid_capacity"},
	{domain.ErrNumberOfTableInvalid, http.StatusBadRequest, "invalid_table_number"},
	{domain.ErrPhoneInvalid, http.StatusBadRequest, "invalid_phone"},
	{domain.ErrNameInvalid, http.StatusBadRequest, "invalid_name"},
	{domain.ErrAddressInvalid, http.StatusBadRequest, "invalid_address"},
	{errInvalidBody, http.StatusBadRequest, "invalid_body"},
}

func writeError(w http.ResponseWriter, err error) {
	for _, e := range errorCodes {
		if errors.Is(err, e.err) {
			writeJSON(w, e.status, errorResponse{Error: err.Error(), Code: e.code})
			return
		}
	}
	slog.Error("internal error", "error", err)
	writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error", Code: "internal"})
}
