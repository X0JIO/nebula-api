package vpn

import (
	"context"
	"errors"
	"testing"
	"time"
)

type expiryWorkerExpirer struct {
	expired int64
	err     error
	calls   int
}

func (e *expiryWorkerExpirer) ExpireVPNEntitlements(context.Context) (int64, error) {
	e.calls++
	return e.expired, e.err
}

type expiryWorkerReconciler struct {
	err   error
	calls int
}

func (r *expiryWorkerReconciler) Sync(context.Context) error {
	r.calls++
	return r.err
}

func TestExpiryWorkerSkipsSyncWithoutExpiredEntitlements(t *testing.T) {
	expirer := &expiryWorkerExpirer{}
	reconciler := &expiryWorkerReconciler{}
	worker := NewExpiryWorker(expirer, reconciler, time.Minute, nil)

	worker.expireAndSync(context.Background())

	if expirer.calls != 1 {
		t.Fatalf("expected one expiry check, got %d", expirer.calls)
	}
	if reconciler.calls != 0 {
		t.Fatalf("expected no Xray sync, got %d", reconciler.calls)
	}
}

func TestExpiryWorkerSyncsWhenEntitlementsExpire(t *testing.T) {
	expirer := &expiryWorkerExpirer{expired: 2}
	reconciler := &expiryWorkerReconciler{}
	worker := NewExpiryWorker(expirer, reconciler, time.Minute, nil)

	worker.expireAndSync(context.Background())

	if reconciler.calls != 1 {
		t.Fatalf("expected one Xray sync, got %d", reconciler.calls)
	}
}

func TestExpiryWorkerContinuesAfterExpiryError(t *testing.T) {
	expirer := &expiryWorkerExpirer{err: errors.New("database unavailable")}
	reconciler := &expiryWorkerReconciler{}
	worker := NewExpiryWorker(expirer, reconciler, time.Minute, nil)

	worker.expireAndSync(context.Background())

	if reconciler.calls != 0 {
		t.Fatalf("expected no Xray sync after expiry error, got %d", reconciler.calls)
	}
}

func TestExpiryWorkerStopsWithContext(t *testing.T) {
	expirer := &expiryWorkerExpirer{}
	worker := NewExpiryWorker(expirer, nil, time.Hour, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		worker.Run(ctx)
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("worker did not stop after context cancellation")
	}
}
