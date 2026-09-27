package usage

import (
	"context"
	"time"

	"github.com/X0JIO/nebula-api/internal/platform/xray"
	"go.uber.org/zap"
)

type statsSource interface {
	Stats(context.Context, string) (*xray.UserStats, error)
}

type Service struct {
	repository *Repository
	source     statsSource
	interval   time.Duration
	logger     *zap.Logger
}

func NewService(
	repository *Repository,
	source statsSource,
	interval time.Duration,
	logger *zap.Logger,
) *Service {
	if interval <= 0 {
		interval = time.Minute
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		repository: repository,
		source:     source,
		interval:   interval,
		logger:     logger,
	}
}

func (s *Service) Stats(ctx context.Context, uuid string) (*xray.UserStats, error) {
	raw, err := s.source.Stats(ctx, uuid)
	if err == nil {
		totals, recordErr := s.repository.Record(ctx, uuid, raw.Upload, raw.Download)
		if recordErr == nil {
			return &xray.UserStats{
				Upload:   totals.Upload,
				Download: totals.Download,
				Total:    totals.Traffic(),
			}, nil
		}
		err = recordErr
	}

	totals, storedErr := s.repository.Get(ctx, uuid)
	if storedErr != nil {
		return nil, err
	}
	return &xray.UserStats{
		Upload:   totals.Upload,
		Download: totals.Download,
		Total:    totals.Traffic(),
	}, nil
}

func (s *Service) Run(ctx context.Context) {
	s.collect(ctx)
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.collect(ctx)
		}
	}
}

func (s *Service) collect(ctx context.Context) {
	uuids, err := s.repository.ListActiveUUIDs(ctx)
	if err != nil {
		s.logger.Error("failed to list VPN users for usage collection", zap.Error(err))
		return
	}

	for _, uuid := range uuids {
		if _, err := s.Stats(ctx, uuid); err != nil {
			s.logger.Warn("failed to collect VPN usage", zap.String("uuid", uuid), zap.Error(err))
		}
	}
}

func (s *Service) Daily(ctx context.Context, uuid string, days int) ([]Daily, error) {
	return s.repository.Daily(ctx, uuid, days)
}

func (s *Service) DailyTotal(ctx context.Context, days int) ([]Daily, error) {
	return s.repository.DailyTotal(ctx, days)
}
