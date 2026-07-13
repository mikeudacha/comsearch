package index

import (
	"context"
	"log/slog"
	"time"
)

type IndexBuilder interface {
	BuildIndex(ctx context.Context) error
}

type Initiator struct {
	log     *slog.Logger
	builder IndexBuilder
	ttl     time.Duration
}

func NewInitiator(log *slog.Logger, builder IndexBuilder, ttl time.Duration) *Initiator {
	return &Initiator{
		log:     log,
		builder: builder,
		ttl:     ttl,
	}
}

func (i *Initiator) Start(ctx context.Context) {
	ticker := time.NewTicker(i.ttl)
	defer ticker.Stop()

	// Build index immediately on start
	if err := i.builder.BuildIndex(ctx); err != nil {
		i.log.Error("failed to build index", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := i.builder.BuildIndex(ctx); err != nil {
				i.log.Error("failed to build index", "error", err)
			}
		}
	}
}
