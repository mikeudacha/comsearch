package broker

import (
	"log/slog"
	"os"
	"testing"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
)

func testLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func startNATS(t *testing.T) string {
	t.Helper()
	opts := &natsserver.Options{Port: -1}
	ns, err := natsserver.NewServer(opts)
	if err != nil {
		t.Fatal(err)
	}
	go ns.Start()
	if !ns.ReadyForConnections(2 * time.Second) {
		t.Fatal("nats server not ready")
	}
	t.Cleanup(ns.Shutdown)
	return ns.ClientURL()
}

func TestConstants(t *testing.T) {
	if SubjectUpdated != "xkcd.db.updated" {
		t.Errorf("unexpected SubjectUpdated: %s", SubjectUpdated)
	}
	if SubjectDropped != "xkcd.db.dropped" {
		t.Errorf("unexpected SubjectDropped: %s", SubjectDropped)
	}
}

func TestNewPublisher_InvalidAddress(t *testing.T) {
	_, err := NewPublisher("nats://invalid-host-that-does-not-exist:9999", testLog())
	if err == nil {
		t.Error("expected error for invalid address")
	}
}

func TestNewPublisher_Success(t *testing.T) {
	url := startNATS(t)
	p, err := NewPublisher(url, testLog())
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
}

func TestNotifyUpdated(t *testing.T) {
	url := startNATS(t)
	p, err := NewPublisher(url, testLog())
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.NotifyUpdated(); err != nil {
		t.Fatal(err)
	}
}

func TestNotifyDropped(t *testing.T) {
	url := startNATS(t)
	p, err := NewPublisher(url, testLog())
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if err := p.NotifyDropped(); err != nil {
		t.Fatal(err)
	}
}

func TestClose(t *testing.T) {
	url := startNATS(t)
	p, err := NewPublisher(url, testLog())
	if err != nil {
		t.Fatal(err)
	}
	p.Close()
}
