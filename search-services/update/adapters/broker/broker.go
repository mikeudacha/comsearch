package broker

import (
	"log/slog"

	"github.com/nats-io/nats.go"
)

const (
	SubjectUpdated = "xkcd.db.updated"
	SubjectDropped = "xkcd.db.dropped"
)

type Publisher struct {
	log  *slog.Logger
	conn *nats.Conn
}

func NewPublisher(address string, log *slog.Logger) (*Publisher, error) {
	nc, err := nats.Connect(address)
	if err != nil {
		return nil, err
	}
	log.Info("connected to NATS broker", "address", address)
	return &Publisher{
		log:  log,
		conn: nc,
	}, nil
}

func (p *Publisher) NotifyUpdated() error {
	err := p.conn.Publish(SubjectUpdated, []byte("updated"))
	if err != nil {
		return err
	}
	if err := p.conn.Flush(); err != nil {
		return err
	}
	p.log.Debug("published event", "subject", SubjectUpdated)
	return nil
}

func (p *Publisher) NotifyDropped() error {
	err := p.conn.Publish(SubjectDropped, []byte("dropped"))
	if err != nil {
		return err
	}
	if err := p.conn.Flush(); err != nil {
		return err
	}
	p.log.Debug("published event", "subject", SubjectDropped)
	return nil
}

func (p *Publisher) Close() {
	p.conn.Close()
}
