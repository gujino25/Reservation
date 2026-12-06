package domain

import (
	"time"
)

type ReservationStatus string

const (
	ReservationStatusActive    ReservationStatus = "active"
	ReservationStatusCancelled ReservationStatus = "cancelled"
	ReservationStatusCompleted ReservationStatus = "completed"
)

const ReservationDuration = 2 * time.Hour

type Reservation struct {
	ID           int64
	TableID      int64
	GuestID      int64
	GuestsAmount int
	CreatedAt    time.Time
	StartsAt     time.Time
	EndsAt       time.Time
	Status       ReservationStatus
}

func NewReservation(now time.Time, tableID, guestID int64, startsAt time.Time, guests int) (Reservation, error) {
	if !startsAt.After(now) {
		return Reservation{}, ErrReservationTime
	}
	if guests <= 0 {
		return Reservation{}, ErrGuestAmountInvalid
	}
	endOfReservation := startsAt.Add(ReservationDuration)

	return Reservation{
		TableID:      tableID,
		GuestID:      guestID,
		GuestsAmount: guests,
		CreatedAt:    now,
		StartsAt:     startsAt,
		EndsAt:       endOfReservation,
		Status:       ReservationStatusActive,
	}, nil
}

func (r *Reservation) Cancel(now time.Time) error {
	if r.Status == ReservationStatusCancelled {
		return ErrReservationAlreadyCancelled
	}
	if !now.Before(r.StartsAt) {
		return ErrReservationAlreadyStarted
	}
	r.Status = ReservationStatusCancelled
	return nil
}

type BookingFilter struct {
	GuestID      int64
	RestaurantID int64
	TableID      int64
	Status       ReservationStatus
	From, To     time.Time
	Limit        int
	Offset       int
}
