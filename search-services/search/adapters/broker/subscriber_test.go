package broker

import (
	"context"
	"log/slog"
	"os"
	"sync/atomic"
	"testing"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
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

type mockBuilder struct {
	buildCalled atomic.Int32
	resetCalled atomic.Int32
}

func (m *mockBuilder) BuildIndex(_ context.Context) error {
	m.buildCalled.Add(1)
	return nil
}

func (m *mockBuilder) ResetIndex() {
	m.resetCalled.Add(1)
}

func TestConstants(t *testing.T) {
	if SubjectUpdated != "xkcd.db.updated" {
		t.Errorf("unexpected SubjectUpdated: %s", SubjectUpdated)
	}
	if SubjectDropped != "xkcd.db.dropped" {
		t.Errorf("unexpected SubjectDropped: %s", SubjectDropped)
	}
}

func TestNewSubscriber_InvalidAddress(t *testing.T) {
	_, err := NewSubscriber("nats://invalid-host-that-does-not-exist:9999", testLog(), nil)
	if err == nil {
		t.Error("expected error for invalid address")
	}
}

func TestNewSubscriber_Success(t *testing.T) {
	url := startNATS(t)
	builder := &mockBuilder{}
	s, err := NewSubscriber(url, testLog(), builder)
	if err != nil {
		t.Fatal(err)
	}
	if s == nil {
		t.Fatal("expected non-nil subscriber")
	}
}

func TestListen_ReceivesUpdated(t *testing.T) {
	url := startNATS(t)
	builder := &mockBuilder{}
	sub, err := NewSubscriber(url, testLog(), builder)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	go sub.Listen(ctx)

	// Publish an update event
	nc, err := nats.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()

	time.Sleep(50 * time.Millisecond)
	if err = nc.Publish(SubjectUpdated, []byte("updated")); err != nil {
		t.Fatal(err)
	}
	if err = nc.Flush(); err != nil {
		t.Fatal(err)
	}

	time.Sleep(100 * time.Millisecond)
	cancel()

	if builder.buildCalled.Load() < 1 {
		t.Error("expected BuildIndex to be called")
	}
}

func TestListen_ReceivesDropped(t *testing.T) {
	url := startNATS(t)
	builder := &mockBuilder{}
	sub, err := NewSubscriber(url, testLog(), builder)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	go sub.Listen(ctx)

	nc, err := nats.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer nc.Close()

	time.Sleep(50 * time.Millisecond)
	if err = nc.Publish(SubjectDropped, []byte("dropped")); err != nil {
		t.Fatal(err)
	}
	if err = nc.Flush(); err != nil {
		t.Fatal(err)
	}

	time.Sleep(100 * time.Millisecond)
	cancel()

	if builder.resetCalled.Load() < 1 {
		t.Error("expected ResetIndex to be called")
	}
}
