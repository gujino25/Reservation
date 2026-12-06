package service

import (
	"context"
	"time"

	"reservation/internal/domain"
)

type tableGetter interface {
	GetByID(ctx context.Context, id int64) (domain.Table, error)
}

type guestGetter interface {
	GetByID(ctx context.Context, id int64) (domain.Guest, error)
}

type bookingStore interface {
	Create(ctx context.Context, b domain.Reservation) (domain.Reservation, error)
	GetByID(ctx context.Context, id int64) (domain.Reservation, error)
	Cancel(ctx context.Context, id int64) error
	List(ctx context.Context, f domain.BookingFilter) ([]domain.Reservation, error)
	CompleteFinished(ctx context.Context, now time.Time) (int64, error)
}

type BookingService struct {
	tables   tableGetter
	guests   guestGetter
	bookings bookingStore
	now      func() time.Time
}

func NewBookingService(tables tableGetter, guests guestGetter, bookings bookingStore) *BookingService {
	return &BookingService{
		tables:   tables,
		guests:   guests,
		bookings: bookings,
		now:      time.Now,
	}
}

func (s *BookingService) WithClock(now func() time.Time) *BookingService {
	s.now = now
	return s
}

func (s *BookingService) Create(ctx context.Context, tableID, guestID int64, startsAt time.Time, guestsCount int) (domain.Reservation, error) {
	res, err := domain.NewReservation(s.now(), tableID, guestID, startsAt, guestsCount)
	if err != nil {
		return domain.Reservation{}, err
	}

	table, err := s.tables.GetByID(ctx, tableID)
	if err != nil {
		return domain.Reservation{}, err
	}

	if _, err := s.guests.GetByID(ctx, guestID); err != nil {
		return domain.Reservation{}, err
	}

	if guestsCount > table.Capacity {
		return domain.Reservation{}, domain.ErrCapacityExceeded
	}

	return s.bookings.Create(ctx, res)
}

func (s *BookingService) Cancel(ctx context.Context, id int64) (domain.Reservation, error) {
	b, err := s.bookings.GetByID(ctx, id)
	if err != nil {
		return domain.Reservation{}, err
	}

	if err := b.Cancel(s.now()); err != nil {
		return domain.Reservation{}, err
	}

	if err := s.bookings.Cancel(ctx, id); err != nil {
		return domain.Reservation{}, err
	}
	return b, nil
}

func (s *BookingService) GetByID(ctx context.Context, id int64) (domain.Reservation, error) {
	return s.bookings.GetByID(ctx, id)
}

func (s *BookingService) List(ctx context.Context, f domain.BookingFilter) ([]domain.Reservation, error) {
	return s.bookings.List(ctx, f)
}

func (s *BookingService) CompleteFinished(ctx context.Context) (int64, error) {
	return s.bookings.CompleteFinished(ctx, s.now())
}

func (s *BookingService) RunCompleter(ctx context.Context, every time.Duration, onError func(error)) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if _, err := s.CompleteFinished(ctx); err != nil && ctx.Err() == nil && onError != nil {
			onError(err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
