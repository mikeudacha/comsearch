package broker

import (
	"context"
	"log/slog"

	"github.com/nats-io/nats.go"
)

const (
	SubjectUpdated = "xkcd.db.updated"
	SubjectDropped = "xkcd.db.dropped"
)

type IndexBuilder interface {
	BuildIndex(ctx context.Context) error
	ResetIndex()
}

type Subscriber struct {
	log     *slog.Logger
	conn    *nats.Conn
	builder IndexBuilder
}

func NewSubscriber(address string, log *slog.Logger, builder IndexBuilder) (*Subscriber, error) {
	nc, err := nats.Connect(address)
	if err != nil {
		return nil, err
	}
	log.Info("connected to NATS broker", "address", address)
	return &Subscriber{
		log:     log,
		conn:    nc,
		builder: builder,
	}, nil
}

func (s *Subscriber) Listen(ctx context.Context) {
	if _, err := s.conn.Subscribe(SubjectUpdated, func(msg *nats.Msg) {
		s.log.Info("received update event, rebuilding index")
		if err := s.builder.BuildIndex(ctx); err != nil {
			s.log.Error("failed to rebuild index", "error", err)
		}
	}); err != nil {
		s.log.Error("failed to subscribe", "subject", SubjectUpdated, "error", err)
		return
	}

	if _, err := s.conn.Subscribe(SubjectDropped, func(msg *nats.Msg) {
		s.log.Info("received drop event, resetting index")
		s.builder.ResetIndex()
	}); err != nil {
		s.log.Error("failed to subscribe", "subject", SubjectDropped, "error", err)
		return
	}

	<-ctx.Done()
	s.conn.Close()
}
