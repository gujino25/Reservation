package domain_test

import (
	"errors"
	"testing"
	"time"

	"reservation/internal/domain"
)

func TestNormalizePhone(t *testing.T) {
	tests := []struct {
		in, want string
		err      error
	}{
		{"", "", nil},
		{"+7 (900) 000-00-01", "+79000000001", nil},
		{"89000000001", "+79000000001", nil},
		{"79000000001", "+79000000001", nil},
		{"+44 20 7946 0958", "+442079460958", nil},
		{"123", "", domain.ErrPhoneInvalid},
		{"abc", "", domain.ErrPhoneInvalid},
		{"+7900000000100000", "", domain.ErrPhoneInvalid},
	}
	for _, tt := range tests {
		got, err := domain.NormalizePhone(tt.in)
		if got != tt.want || !errors.Is(err, tt.err) {
			t.Errorf("NormalizePhone(%q) = %q, %v; want %q, %v", tt.in, got, err, tt.want, tt.err)
		}
	}
}

func TestBuildGuestAndRestaurant(t *testing.T) {
	now := time.Now()
	if _, err := domain.BuildGuest("  ", "", now); !errors.Is(err, domain.ErrNameInvalid) {
		t.Fatalf("empty name: %v", err)
	}
	g, err := domain.BuildGuest(" Ivan ", "8 900 000 00 01", now)
	if err != nil || g.Name != "Ivan" || g.Phone != "+79000000001" {
		t.Fatalf("got %+v, %v", g, err)
	}
	if _, err := domain.BuildRestaurant("A", " ", now); !errors.Is(err, domain.ErrAddressInvalid) {
		t.Fatalf("empty address: %v", err)
	}
}

func TestReservationWithClock(t *testing.T) {
	now := time.Date(2030, 1, 1, 12, 0, 0, 0, time.UTC)
	if _, err := domain.NewReservation(now, 1, 1, now, 2); !errors.Is(err, domain.ErrReservationTime) {
		t.Fatalf("start == now must fail, got %v", err)
	}
	start := now.Add(time.Hour)
	r, err := domain.NewReservation(now, 1, 1, start, 2)
	if err != nil || !r.EndsAt.Equal(start.Add(domain.ReservationDuration)) || !r.CreatedAt.Equal(now) {
		t.Fatalf("got %+v, %v", r, err)
	}
	if err := r.Cancel(start); !errors.Is(err, domain.ErrReservationAlreadyStarted) {
		t.Fatalf("cancel at start: %v", err)
	}
	if err := r.Cancel(now); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if err := r.Cancel(now); !errors.Is(err, domain.ErrReservationAlreadyCancelled) {
		t.Fatalf("second cancel: %v", err)
	}
}
