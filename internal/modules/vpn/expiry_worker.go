package vpn

import (
	"context"
	"time"

	"go.uber.org/zap"
)

type entitlementExpirer interface {
	ExpireVPNEntitlements(context.Context) (int64, error)
}

type ExpiryWorker struct {
	expirer    entitlementExpirer
	reconciler vpnReconciler
	interval   time.Duration
	logger     *zap.Logger
}

func NewExpiryWorker(
	expirer entitlementExpirer,
	reconciler vpnReconciler,
	interval time.Duration,
	logger *zap.Logger,
) *ExpiryWorker {
	if interval <= 0 {
		interval = time.Minute
	}
	if logger == nil {
		logger = zap.NewNop()
	}

	return &ExpiryWorker{
		expirer:    expirer,
		reconciler: reconciler,
		interval:   interval,
		logger:     logger,
	}
}

func (w *ExpiryWorker) Run(ctx context.Context) {
	w.expireAndSync(ctx)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.expireAndSync(ctx)
		}
	}
}

func (w *ExpiryWorker) expireAndSync(ctx context.Context) {
	expired, err := w.expirer.ExpireVPNEntitlements(ctx)
	if err != nil {
		w.logger.Error("failed to expire VPN entitlements", zap.Error(err))
		return
	}
	if expired == 0 || w.reconciler == nil {
		return
	}

	if err := w.reconciler.Sync(ctx); err != nil {
		w.logger.Error(
			"failed to sync Xray after VPN entitlement expiry",
			zap.Int64("expired_entitlements", expired),
			zap.Error(err),
		)
		return
	}

	w.logger.Info(
		"expired VPN entitlements removed from Xray",
		zap.Int64("expired_entitlements", expired),
	)
}
