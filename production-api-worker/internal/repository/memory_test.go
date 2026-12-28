package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"golang-learning-notes/production-api-worker/internal/domain"
)

func TestMemoryStoreCanceledBeforeTransaction(t *testing.T) {
	store := NewMemoryStore()
	for _, tc := range []struct {
		name        string
		makeContext func() (context.Context, context.CancelFunc)
		want        error
	}{
		{"canceled", func() (context.Context, context.CancelFunc) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			return ctx, cancel
		}, context.Canceled},
		{"expired", func() (context.Context, context.CancelFunc) {
			return context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		}, context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.makeContext()
			defer cancel()
			called := false
			err := store.WithTx(ctx, nil, func(tx Tx) error {
				called = true
				return tx.InsertJob(context.Background(), domain.Job{ID: tc.name})
			})
			if called || !errors.Is(err, tc.want) {
				t.Errorf("callback called=%v, error=%v; want false, %v", called, err, tc.want)
			}
			if _, err := store.GetJob(context.Background(), tc.name); !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("canceled operation persisted job: %v", err)
			}
		})
	}
}

func TestMemoryStoreCancellationBeforeCommitRollsBack(t *testing.T) {
	store := NewMemoryStore()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := store.WithTx(ctx, nil, func(tx Tx) error {
		if err := tx.InsertJob(ctx, domain.Job{ID: "uncommitted"}); err != nil {
			return err
		}
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v, want context.Canceled", err)
	}
	if _, err := store.GetJob(context.Background(), "uncommitted"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("canceled transaction persisted job: %v", err)
	}
}

func TestMemoryStoreCanceledReadAndNormalCommit(t *testing.T) {
	store := NewMemoryStore()
	live := context.Background()
	if err := store.WithTx(live, nil, func(tx Tx) error {
		return tx.InsertJob(live, domain.Job{ID: "committed", Status: domain.JobPending})
	}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(live)
	cancel()
	if _, err := store.GetJob(ctx, "committed"); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled read got %v, want context.Canceled", err)
	}
	job, err := store.GetJob(live, "committed")
	if err != nil || job.ID != "committed" || job.Status != domain.JobPending {
		t.Fatalf("normal commit got %+v, %v", job, err)
	}
}
