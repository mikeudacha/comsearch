package index

import (
	"context"
	"log/slog"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

type mockBuilder struct {
	called atomic.Int32
	err    error
}

func (m *mockBuilder) BuildIndex(_ context.Context) error {
	m.called.Add(1)
	return m.err
}

func testLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func TestInitiator_BuildsOnStart(t *testing.T) {
	builder := &mockBuilder{}
	initiator := NewInitiator(testLog(), builder, time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	go initiator.Start(ctx)

	// Wait for initial build
	time.Sleep(100 * time.Millisecond)

	if builder.called.Load() < 1 {
		t.Error("expected BuildIndex to be called at least once on start")
	}
}

func TestInitiator_PeriodicBuild(t *testing.T) {
	builder := &mockBuilder{}
	initiator := NewInitiator(testLog(), builder, 50*time.Millisecond)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	go initiator.Start(ctx)

	time.Sleep(180 * time.Millisecond)

	// Initial build + at least 2 ticks
	if builder.called.Load() < 3 {
		t.Errorf("expected at least 3 calls, got %d", builder.called.Load())
	}
}

func TestNewInitiator(t *testing.T) {
	i := NewInitiator(testLog(), &mockBuilder{}, time.Second)
	if i == nil {
		t.Fatal("expected non-nil initiator")
	}
}
