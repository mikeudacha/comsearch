package search

import (
	"context"
	"net"
	"testing"

	searchpb "comsearch/proto/search"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type mockSearchServer struct {
	searchpb.UnimplementedSearchServer
	searchResp *searchpb.SearchReply
}

func (m *mockSearchServer) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}
func (m *mockSearchServer) Search(_ context.Context, _ *searchpb.SearchRequest) (*searchpb.SearchReply, error) {
	return m.searchResp, nil
}
func (m *mockSearchServer) SearchIndex(_ context.Context, _ *searchpb.SearchRequest) (*searchpb.SearchReply, error) {
	return m.searchResp, nil
}

func startMockSearchServer(t *testing.T, srv *mockSearchServer) string {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := grpc.NewServer()
	searchpb.RegisterSearchServer(s, srv)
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
	addr := startMockSearchServer(t, &mockSearchServer{})
	c, _ := NewClient(addr, nil)
	if err := c.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestSearch(t *testing.T) {
	addr := startMockSearchServer(t, &mockSearchServer{
		searchResp: &searchpb.SearchReply{Comics: []*searchpb.Comic{{Id: 1, Url: "u1"}}},
	})
	c, _ := NewClient(addr, nil)
	comics, err := c.Search(context.Background(), "test", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(comics) != 1 {
		t.Errorf("expected 1 comic, got %d", len(comics))
	}
	if comics[0].ID != 1 {
		t.Errorf("expected id 1, got %d", comics[0].ID)
	}
}

func TestSearchIndex(t *testing.T) {
	addr := startMockSearchServer(t, &mockSearchServer{
		searchResp: &searchpb.SearchReply{Comics: []*searchpb.Comic{{Id: 2, Url: "u2"}}},
	})
	c, _ := NewClient(addr, nil)
	comics, err := c.SearchIndex(context.Background(), "test", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(comics) != 1 {
		t.Errorf("expected 1 comic, got %d", len(comics))
	}
}
