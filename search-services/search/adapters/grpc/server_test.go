package grpc

import (
	"context"
	"errors"
	"testing"

	searchpb "comsearch/proto/search"
	"comsearch/search/core"
	"google.golang.org/protobuf/types/known/emptypb"
)

type mockSearcher struct {
	result []core.Comics
	err    error
}

func (m *mockSearcher) Search(_ context.Context, _ string, _ int) ([]core.Comics, error) {
	return m.result, m.err
}

func (m *mockSearcher) SearchIndex(_ context.Context, _ string, _ int) ([]core.Comics, error) {
	return m.result, m.err
}

func TestPing(t *testing.T) {
	s := NewServer(&mockSearcher{})
	_, err := s.Ping(context.Background(), &emptypb.Empty{})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSearch_Success(t *testing.T) {
	s := NewServer(&mockSearcher{result: []core.Comics{{ID: 1, URL: "u1"}}})
	resp, err := s.Search(context.Background(), &searchpb.SearchRequest{Phrase: "cat", Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.GetComics()) != 1 {
		t.Errorf("expected 1 comic, got %d", len(resp.GetComics()))
	}
	if resp.GetComics()[0].GetId() != 1 {
		t.Errorf("expected id 1, got %d", resp.GetComics()[0].GetId())
	}
}

func TestSearch_Error(t *testing.T) {
	s := NewServer(&mockSearcher{err: errors.New("fail")})
	_, err := s.Search(context.Background(), &searchpb.SearchRequest{Phrase: "cat", Limit: 10})
	if err == nil {
		t.Error("expected error")
	}
}

func TestSearchIndex_Success(t *testing.T) {
	s := NewServer(&mockSearcher{result: []core.Comics{{ID: 2, URL: "u2"}}})
	resp, err := s.SearchIndex(context.Background(), &searchpb.SearchRequest{Phrase: "dog", Limit: 5})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.GetComics()) != 1 {
		t.Errorf("expected 1 comic, got %d", len(resp.GetComics()))
	}
}

func TestSearchIndex_Error(t *testing.T) {
	s := NewServer(&mockSearcher{err: errors.New("fail")})
	_, err := s.SearchIndex(context.Background(), &searchpb.SearchRequest{Phrase: "dog", Limit: 5})
	if err == nil {
		t.Error("expected error")
	}
}
