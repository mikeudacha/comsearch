package update

import (
	"context"
	"net"
	"testing"

	"comsearch/api/core"
	updatepb "comsearch/proto/update"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type mockUpdateServer struct {
	updatepb.UnimplementedUpdateServer
	statusResp *updatepb.StatusReply
	statsResp  *updatepb.StatsReply
	updateErr  error
	dropErr    error
}

func (m *mockUpdateServer) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (m *mockUpdateServer) Status(_ context.Context, _ *emptypb.Empty) (*updatepb.StatusReply, error) {
	return m.statusResp, nil
}
func (m *mockUpdateServer) Stats(_ context.Context, _ *emptypb.Empty) (*updatepb.StatsReply, error) {
	return m.statsResp, nil
}
func (m *mockUpdateServer) Update(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if m.updateErr != nil {
		return nil, m.updateErr
	}
	return &emptypb.Empty{}, nil
}
func (m *mockUpdateServer) Drop(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if m.dropErr != nil {
		return nil, m.dropErr
	}
	return &emptypb.Empty{}, nil
}

func startMockUpdateServer(t *testing.T, srv *mockUpdateServer) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := grpc.NewServer()
	updatepb.RegisterUpdateServer(s, srv)
	go func() { _ = s.Serve(lis) }()
	t.Cleanup(s.Stop)
	return lis.Addr().String()
}

func TestNewClient(t *testing.T) {
	c, err := NewClient("localhost:9999", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c == nil {
		t.Fatal("expected non-nil client")
	}
}

func TestPing(t *testing.T) {
	addr := startMockUpdateServer(t, &mockUpdateServer{})
	c, err := NewClient(addr, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestStatus(t *testing.T) {
	addr := startMockUpdateServer(t, &mockUpdateServer{
		statusResp: &updatepb.StatusReply{Status: updatepb.Status_STATUS_IDLE},
	})
	c, _ := NewClient(addr, nil)
	st, err := c.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st != core.StatusUpdateIdle {
		t.Errorf("expected idle, got %s", st)
	}
}

func TestStatusRunning(t *testing.T) {
	addr := startMockUpdateServer(t, &mockUpdateServer{
		statusResp: &updatepb.StatusReply{Status: updatepb.Status_STATUS_RUNNING},
	})
	c, _ := NewClient(addr, nil)
	st, err := c.Status(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if st != core.StatusUpdateRunning {
		t.Errorf("expected running, got %s", st)
	}
}

func TestStats(t *testing.T) {
	addr := startMockUpdateServer(t, &mockUpdateServer{
		statsResp: &updatepb.StatsReply{WordsTotal: 100, WordsUnique: 50, ComicsFetched: 10, ComicsTotal: 20},
	})
	c, _ := NewClient(addr, nil)
	stats, err := c.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.WordsTotal != 100 {
		t.Errorf("expected 100, got %d", stats.WordsTotal)
	}
}

func TestUpdate_Success(t *testing.T) {
	addr := startMockUpdateServer(t, &mockUpdateServer{})
	c, _ := NewClient(addr, nil)
	err := c.Update(context.Background())
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpdate_AlreadyExists(t *testing.T) {
	addr := startMockUpdateServer(t, &mockUpdateServer{
		updateErr: status.Error(codes.AlreadyExists, "running"),
	})
	c, _ := NewClient(addr, nil)
	err := c.Update(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if err != core.ErrAlreadyExists {
		t.Errorf("expected ErrAlreadyExists, got %v", err)
	}
}

func TestDrop_Success(t *testing.T) {
	addr := startMockUpdateServer(t, &mockUpdateServer{})
	c, _ := NewClient(addr, nil)
	err := c.Drop(context.Background())
	if err != nil {
		t.Fatal(err)
	}
}

func TestDrop_AlreadyExists(t *testing.T) {
	addr := startMockUpdateServer(t, &mockUpdateServer{
		dropErr: status.Error(codes.AlreadyExists, "running"),
	})
	c, _ := NewClient(addr, nil)
	err := c.Drop(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if err != core.ErrAlreadyExists {
		t.Errorf("expected ErrAlreadyExists, got %v", err)
	}
}
