package core

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
)

type Service struct {
	log         *slog.Logger
	db          DB
	xkcd        XKCD
	words       Words
	notifier    EventNotifier
	concurrency int
	running     atomic.Bool
}

func NewService(
	log *slog.Logger, db DB, xkcd XKCD, words Words, notifier EventNotifier, concurrency int,
) (*Service, error) {
	if concurrency < 1 {
		return nil, fmt.Errorf("wrong concurrency specified: %d", concurrency)
	}
	return &Service{
		log:         log,
		db:          db,
		xkcd:        xkcd,
		words:       words,
		notifier:    notifier,
		concurrency: concurrency,
	}, nil
}

func (s *Service) Update(ctx context.Context) error {
	if !s.running.CompareAndSwap(false, true) {
		return ErrAlreadyExists
	}
	defer s.running.Store(false)

	lastID, err := s.xkcd.LastID(ctx)
	if err != nil {
		return fmt.Errorf("failed to get last XKCD id: %w", err)
	}

	existingIDs, err := s.db.IDs(ctx)
	if err != nil {
		return fmt.Errorf("failed to get existing IDs: %w", err)
	}

	existing := make(map[int]bool, len(existingIDs))
	for _, id := range existingIDs {
		existing[id] = true
	}

	var missing []int
	for id := 1; id <= lastID; id++ {
		if id == 404 {
			continue
		}
		if !existing[id] {
			missing = append(missing, id)
		}
	}

	if len(missing) == 0 {
		s.log.Info("no new comics to fetch")
		return nil
	}

	s.log.Info("fetching comics", "count", len(missing))

	jobs := make(chan int, len(missing))
	for _, id := range missing {
		jobs <- id
	}
	close(jobs)

	var wg sync.WaitGroup
	for i := 0; i < s.concurrency; i++ {
		wg.Go(func() {
			for id := range jobs {
				if ctx.Err() != nil {
					return
				}
				if err := s.processComic(ctx, id); err != nil {
					s.log.Error("failed to process comic", "id", id, "error", err)
				}
			}
		})
	}

	wg.Wait()
	s.log.Info("update finished")

	if s.notifier != nil {
		if err := s.notifier.NotifyUpdated(); err != nil {
			s.log.Error("failed to notify about update", "error", err)
		}
	}

	return nil
}

func (s *Service) processComic(ctx context.Context, id int) error {
	info, err := s.xkcd.Get(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get comic %d: %w", id, err)
	}

	words, err := s.words.Norm(ctx, info.Description)
	if err != nil {
		return fmt.Errorf("failed to normalize words for comic %d: %w", id, err)
	}

	comic := Comics{
		ID:    info.ID,
		URL:   info.URL,
		Words: words,
	}

	if err := s.db.Add(ctx, comic); err != nil {
		return fmt.Errorf("failed to save comic %d: %w", id, err)
	}

	return nil
}

func (s *Service) Stats(ctx context.Context) (ServiceStats, error) {
	dbStats, err := s.db.Stats(ctx)
	if err != nil {
		return ServiceStats{}, fmt.Errorf("failed to get db stats: %w", err)
	}

	lastID, err := s.xkcd.LastID(ctx)
	if err != nil {
		return ServiceStats{}, fmt.Errorf("failed to get last XKCD id: %w", err)
	}

	return ServiceStats{
		DBStats:     dbStats,
		ComicsTotal: lastID - 1,
	}, nil
}

func (s *Service) Status(_ context.Context) ServiceStatus {
	if s.running.Load() {
		return StatusRunning
	}
	return StatusIdle
}

func (s *Service) Drop(ctx context.Context) error {
	if !s.running.CompareAndSwap(false, true) {
		return ErrAlreadyExists
	}
	defer s.running.Store(false)

	err := s.db.Drop(ctx)
	if err != nil {
		return err
	}

	if s.notifier != nil {
		if err := s.notifier.NotifyDropped(); err != nil {
			s.log.Error("failed to notify about drop", "error", err)
		}
	}

	return nil
}
