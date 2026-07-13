package grpc

import (
	"context"
	"errors"
	"testing"

	"comsearch/update/core"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

// --- Mocks ---

type mockService struct {
	statusVal core.ServiceStatus
	statsVal  core.ServiceStats
	statsErr  error
	updateErr error
	dropErr   error
}

func (m *mockService) Update(_ context.Context) error { return m.updateErr }
func (m *mockService) Stats(_ context.Context) (core.ServiceStats, error) {
	return m.statsVal, m.statsErr
}
func (m *mockService) Status(_ context.Context) core.ServiceStatus { return m.statusVal }
func (m *mockService) Drop(_ context.Context) error                { return m.dropErr }

// --- Tests ---

func TestPing(t *testing.T) {
	s := NewServer(&mockService{})
	_, err := s.Ping(context.Background(), &emptypb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
}

func TestStatus_Idle(t *testing.T) {
	s := NewServer(&mockService{statusVal: core.StatusIdle})
	resp, err := s.Status(context.Background(), &emptypb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.GetStatus().String() != "STATUS_IDLE" {
		t.Errorf("expected STATUS_IDLE, got %s", resp.GetStatus().String())
	}
}

func TestStatus_Running(t *testing.T) {
	s := NewServer(&mockService{statusVal: core.StatusRunning})
	resp, err := s.Status(context.Background(), &emptypb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.GetStatus().String() != "STATUS_RUNNING" {
		t.Errorf("expected STATUS_RUNNING, got %s", resp.GetStatus().String())
	}
}

func TestUpdate_Success(t *testing.T) {
	s := NewServer(&mockService{})
	_, err := s.Update(context.Background(), &emptypb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
}

func TestUpdate_AlreadyExists(t *testing.T) {
	s := NewServer(&mockService{updateErr: core.ErrAlreadyExists})
	_, err := s.Update(context.Background(), &emptypb.Empty{})
	if err == nil {
		t.Fatal("expected error")
	}
	if status.Code(err) != codes.AlreadyExists {
		t.Errorf("expected AlreadyExists code, got %v", status.Code(err))
	}
}

func TestUpdate_InternalError(t *testing.T) {
	s := NewServer(&mockService{updateErr: errors.New("fail")})
	_, err := s.Update(context.Background(), &emptypb.Empty{})
	if err == nil {
		t.Fatal("expected error")
	}
	if status.Code(err) != codes.Internal {
		t.Errorf("expected Internal code, got %v", status.Code(err))
	}
}

func TestStats_Success(t *testing.T) {
	s := NewServer(&mockService{statsVal: core.ServiceStats{DBStats: core.DBStats{WordsTotal: 100}}})
	resp, err := s.Stats(context.Background(), &emptypb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
	if resp.GetWordsTotal() != 100 {
		t.Errorf("expected 100, got %d", resp.GetWordsTotal())
	}
}

func TestStats_Error(t *testing.T) {
	s := NewServer(&mockService{statsErr: errors.New("fail")})
	_, err := s.Stats(context.Background(), &emptypb.Empty{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDrop_Success(t *testing.T) {
	s := NewServer(&mockService{})
	_, err := s.Drop(context.Background(), &emptypb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDrop_AlreadyExists(t *testing.T) {
	s := NewServer(&mockService{dropErr: core.ErrAlreadyExists})
	_, err := s.Drop(context.Background(), &emptypb.Empty{})
	if err == nil {
		t.Fatal("expected error")
	}
	if status.Code(err) != codes.AlreadyExists {
		t.Errorf("expected AlreadyExists code, got %v", status.Code(err))
	}
}
