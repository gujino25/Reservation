package postgres

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"reservation/internal/domain"
	"reservation/internal/repository"
)

type BookingRepo struct {
	pool *pgxpool.Pool
}

var _ repository.BookingRepository = (*BookingRepo)(nil)

func NewBookingRepo(pool *pgxpool.Pool) *BookingRepo {
	return &BookingRepo{pool: pool}
}

func (r *BookingRepo) Create(ctx context.Context, b domain.Reservation) (domain.Reservation, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO bookings (table_id, guest_id, starts_at, ends_at, guests_count, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		b.TableID, b.GuestID, b.StartsAt, b.EndsAt, b.GuestsAmount, b.Status, b.CreatedAt,
	).Scan(&b.ID)
	if err != nil {
		return domain.Reservation{}, mapError(err)
	}
	return b, nil
}

func (r *BookingRepo) GetByID(ctx context.Context, id int64) (domain.Reservation, error) {
	var b domain.Reservation
	err := r.pool.QueryRow(ctx,
		`SELECT id, table_id, guest_id, guests_count, created_at, starts_at, ends_at, status
		 FROM bookings WHERE id = $1`, id,
	).Scan(&b.ID, &b.TableID, &b.GuestID, &b.GuestsAmount, &b.CreatedAt, &b.StartsAt, &b.EndsAt, &b.Status)
	if err != nil {
		return domain.Reservation{}, mapError(err)
	}
	return b, nil
}

func (r *BookingRepo) Update(ctx context.Context, b domain.Reservation) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE bookings
		 SET table_id = $2, guest_id = $3, starts_at = $4, ends_at = $5,
		     guests_count = $6, status = $7, created_at = $8
		 WHERE id = $1`,
		b.ID, b.TableID, b.GuestID, b.StartsAt, b.EndsAt, b.GuestsAmount, b.Status, b.CreatedAt,
	)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *BookingRepo) Cancel(ctx context.Context, id int64) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE bookings SET status = $2 WHERE id = $1 AND status = $3 AND starts_at > now()`,
		id, domain.ReservationStatusCancelled, domain.ReservationStatusActive,
	)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		var status domain.ReservationStatus
		var started bool
		if err := r.pool.QueryRow(ctx, `SELECT status, starts_at <= now() FROM bookings WHERE id = $1`, id).Scan(&status, &started); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return domain.ErrNotFound
			}
			return err
		}
		if started {
			return domain.ErrReservationAlreadyStarted
		}
		return domain.ErrReservationAlreadyCancelled
	}
	return nil
}

const bookingColumns = `b.id, b.table_id, b.guest_id, b.guests_count, b.created_at, b.starts_at, b.ends_at, b.status`

const maxListLimit = 200

func (r *BookingRepo) List(ctx context.Context, f domain.BookingFilter) ([]domain.Reservation, error) {
	q := `SELECT ` + bookingColumns + ` FROM bookings b JOIN tables t ON t.id = b.table_id WHERE true`
	var args []any
	add := func(cond string, v any) {
		args = append(args, v)
		q += " AND " + strings.ReplaceAll(cond, "?", "$"+strconv.Itoa(len(args)))
	}
	if f.GuestID > 0 {
		add("b.guest_id = ?", f.GuestID)
	}
	if f.RestaurantID > 0 {
		add("t.restaurant_id = ?", f.RestaurantID)
	}
	if f.TableID > 0 {
		add("b.table_id = ?", f.TableID)
	}
	if f.Status != "" {
		add("b.status = ?", string(f.Status))
	}
	if !f.From.IsZero() {
		add("b.ends_at > ?", f.From)
	}
	if !f.To.IsZero() {
		add("b.starts_at < ?", f.To)
	}
	limit := f.Limit
	if limit <= 0 || limit > maxListLimit {
		limit = maxListLimit
	}
	args = append(args, limit, max(f.Offset, 0))
	q += " ORDER BY b.starts_at, b.id LIMIT $" + strconv.Itoa(len(args)-1) + " OFFSET $" + strconv.Itoa(len(args))

	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	res := make([]domain.Reservation, 0)
	for rows.Next() {
		var b domain.Reservation
		if err := rows.Scan(&b.ID, &b.TableID, &b.GuestID, &b.GuestsAmount, &b.CreatedAt, &b.StartsAt, &b.EndsAt, &b.Status); err != nil {
			return nil, mapError(err)
		}
		res = append(res, b)
	}
	return res, mapError(rows.Err())
}

func (r *BookingRepo) CompleteFinished(ctx context.Context, now time.Time) (int64, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE bookings SET status = $1 WHERE status = $2 AND ends_at <= $3`,
		domain.ReservationStatusCompleted, domain.ReservationStatusActive, now,
	)
	if err != nil {
		return 0, mapError(err)
	}
	return tag.RowsAffected(), nil
}
