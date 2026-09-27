package billing

import (
	"context"
	"time"

	"go.uber.org/zap"
)

type ReconciliationWorker struct {
	service  *Service
	client   *YooKassaClient
	interval time.Duration
	logger   *zap.Logger
}

func NewReconciliationWorker(
	service *Service,
	client *YooKassaClient,
	interval time.Duration,
	logger *zap.Logger,
) *ReconciliationWorker {
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	return &ReconciliationWorker{service: service, client: client, interval: interval, logger: logger}
}

func (w *ReconciliationWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.reconcile(ctx)
		}
	}
}

func (w *ReconciliationWorker) reconcile(ctx context.Context) {
	payloads, err := w.service.repository.ListRetryableWebhookPayloads(ctx, 100)
	if err != nil {
		w.logger.Error("failed to load retryable billing webhooks", zap.Error(err))
		return
	}
	for _, payload := range payloads {
		if err := w.service.ProcessYooKassaWebhook(ctx, payload, w.client); err != nil {
			w.logger.Warn("billing webhook reconciliation failed", zap.Error(err))
		}
	}
}
