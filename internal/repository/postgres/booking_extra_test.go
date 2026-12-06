//go:build integration

package postgres_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"reservation/internal/domain"
	"reservation/internal/repository/postgres"
)

func TestBookingRepo_ConcurrentSameSlot(t *testing.T) {
	cleanup(t)
	ctx := context.Background()
	repo := postgres.NewBookingRepo(testPool)
	tableID, guestID := seed(t)
	start := time.Now().Add(72 * time.Hour).Truncate(time.Microsecond)

	const n = 20
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = repo.Create(ctx, newBooking(tableID, guestID, start))
		}()
	}
	wg.Wait()

	ok, busy := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			ok++
		case errors.Is(err, domain.ErrTableBusy):
			busy++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if ok != 1 || busy != n-1 {
		t.Fatalf("ok=%d busy=%d, want 1 and %d", ok, busy, n-1)
	}
}

func TestBookingRepo_BackToBackAllowed(t *testing.T) {
	cleanup(t)
	ctx := context.Background()
	repo := postgres.NewBookingRepo(testPool)
	tableID, guestID := seed(t)
	start := time.Now().Add(72 * time.Hour).Truncate(time.Microsecond)

	if _, err := repo.Create(ctx, newBooking(tableID, guestID, start)); err != nil {
		t.Fatal(err)
	}

	if _, err := repo.Create(ctx, newBooking(tableID, guestID, start.Add(domain.ReservationDuration))); err != nil {
		t.Fatalf("back-to-back must be allowed: %v", err)
	}

	if _, err := repo.Create(ctx, newBooking(tableID, guestID, start.Add(domain.ReservationDuration-time.Minute))); !errors.Is(err, domain.ErrTableBusy) {
		t.Fatalf("overlap must fail with ErrTableBusy, got %v", err)
	}
}

func TestBookingRepo_ListAndComplete(t *testing.T) {
	cleanup(t)
	ctx := context.Background()
	repo := postgres.NewBookingRepo(testPool)
	tableID, guestID := seed(t)
	base := time.Now().Add(72 * time.Hour).Truncate(time.Microsecond)

	var ids []int64
	for i := range 3 {
		b, err := repo.Create(ctx, newBooking(tableID, guestID, base.Add(time.Duration(i)*3*time.Hour)))
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, b.ID)
	}
	if err := repo.Cancel(ctx, ids[1]); err != nil {
		t.Fatal(err)
	}

	all, err := repo.List(ctx, domain.BookingFilter{GuestID: guestID})
	if err != nil || len(all) != 3 || all[0].ID != ids[0] {
		t.Fatalf("all: %v %v", all, err)
	}
	active, _ := repo.List(ctx, domain.BookingFilter{TableID: tableID, Status: domain.ReservationStatusActive})
	if len(active) != 2 {
		t.Fatalf("active: %d", len(active))
	}
	page, _ := repo.List(ctx, domain.BookingFilter{Limit: 1, Offset: 1})
	if len(page) != 1 || page[0].ID != ids[1] {
		t.Fatalf("page: %+v", page)
	}
	window, _ := repo.List(ctx, domain.BookingFilter{From: base.Add(4 * time.Hour), To: base.Add(4*time.Hour + time.Minute)})
	if len(window) != 1 || window[0].ID != ids[1] {
		t.Fatalf("window: %+v", window)
	}
	if other, _ := repo.List(ctx, domain.BookingFilter{GuestID: guestID + 100}); len(other) != 0 {
		t.Fatalf("other guest: %v", other)
	}

	n, err := repo.CompleteFinished(ctx, base.Add(2*time.Hour+time.Minute))
	if err != nil || n != 1 {
		t.Fatalf("completed %d, %v", n, err)
	}
	got, _ := repo.GetByID(ctx, ids[0])
	if got.Status != domain.ReservationStatusCompleted {
		t.Fatalf("status %s", got.Status)
	}
	got, _ = repo.GetByID(ctx, ids[1])
	if got.Status != domain.ReservationStatusCancelled {
		t.Fatalf("cancelled must stay cancelled, got %s", got.Status)
	}
}

func TestTableRepo_ListAvailable(t *testing.T) {
	cleanup(t)
	ctx := context.Background()
	tableID, guestID := seed(t)
	tbl, _ := postgres.NewTableRepo(testPool).GetByID(ctx, tableID)
	tables := postgres.NewTableRepo(testPool)
	big, err := tables.Create(ctx, mustTable(t, tbl.RestaurantID, 2, 8))
	if err != nil {
		t.Fatal(err)
	}

	start := time.Now().Add(72 * time.Hour).Truncate(time.Microsecond)
	end := start.Add(domain.ReservationDuration)
	if _, err := postgres.NewBookingRepo(testPool).Create(ctx, newBooking(tableID, guestID, start)); err != nil {
		t.Fatal(err)
	}

	free, err := tables.ListAvailable(ctx, tbl.RestaurantID, start, end, 2)
	if err != nil || len(free) != 1 || free[0].ID != big.ID {
		t.Fatalf("busy slot: %+v %v", free, err)
	}
	free, _ = tables.ListAvailable(ctx, tbl.RestaurantID, start, end, 6)
	if len(free) != 1 || free[0].ID != big.ID {
		t.Fatalf("capacity 6: %+v", free)
	}
	free, _ = tables.ListAvailable(ctx, tbl.RestaurantID, end, end.Add(domain.ReservationDuration), 2)
	if len(free) != 2 {
		t.Fatalf("slot right after must be free for both: %+v", free)
	}
}

func TestSchema_Constraints(t *testing.T) {
	cleanup(t)
	ctx := context.Background()
	tableID, _ := seed(t)
	for name, q := range map[string]string{
		"capacity":   `INSERT INTO tables (restaurant_id, number, capacity) SELECT restaurant_id, 99, 0 FROM tables WHERE id = ` + "$1",
		"guest name": `INSERT INTO guests (name) SELECT NULL WHERE $1 > 0`,
	} {
		if _, err := testPool.Exec(ctx, q, tableID); err == nil {
			t.Errorf("%s: constraint violation expected", name)
		}
	}
}
