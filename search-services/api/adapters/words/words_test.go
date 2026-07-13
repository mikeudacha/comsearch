package words

import (
	"context"
	"net"
	"testing"

	wordspb "comsearch/proto/words"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type mockWordsServer struct {
	wordspb.UnimplementedWordsServer
	normResp *wordspb.WordsReply
}

func (m *mockWordsServer) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (m *mockWordsServer) Norm(_ context.Context, _ *wordspb.WordsRequest) (*wordspb.WordsReply, error) {
	return m.normResp, nil
}

func startMockWordsServer(t *testing.T, srv *mockWordsServer) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := grpc.NewServer()
	wordspb.RegisterWordsServer(s, srv)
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
	addr := startMockWordsServer(t, &mockWordsServer{})
	c, _ := NewClient(addr, nil)
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestNorm(t *testing.T) {
	addr := startMockWordsServer(t, &mockWordsServer{
		normResp: &wordspb.WordsReply{Words: []string{"cat", "dog"}},
	})
	c, _ := NewClient(addr, nil)
	words, err := c.Norm(context.Background(), "cat and dog")
	if err != nil {
		t.Fatal(err)
	}
	if len(words) != 2 {
		t.Errorf("expected 2 words, got %d", len(words))
	}
}
