package core

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"testing"
)

// --- Mocks ---

type mockDB struct {
	searchResult []Comics
	searchErr    error
	allResult    []ComicsWithWords
	allErr       error
}

func (m *mockDB) Search(_ context.Context, _ []string, _ int) ([]Comics, error) {
	return m.searchResult, m.searchErr
}

func (m *mockDB) AllComicsWithWords(_ context.Context) ([]ComicsWithWords, error) {
	return m.allResult, m.allErr
}

type mockWords struct {
	words []string
	err   error
}

func (m *mockWords) Norm(_ context.Context, _ string) ([]string, error) {
	return m.words, m.err
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

// --- Tests ---

func TestNewService(t *testing.T) {
	s := NewService(testLogger(), &mockDB{}, &mockWords{})
	if s == nil {
		t.Fatal("expected non-nil service")
	}
}

func TestSearch_Success(t *testing.T) {
	db := &mockDB{searchResult: []Comics{{ID: 1, URL: "http://x/1"}}}
	words := &mockWords{words: []string{"test"}}
	s := NewService(testLogger(), db, words)

	result, err := s.Search(context.Background(), "test", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 1 {
		t.Errorf("expected 1 result, got %d", len(result))
	}
}

func TestSearch_EmptyWords(t *testing.T) {
	words := &mockWords{words: []string{}}
	s := NewService(testLogger(), &mockDB{}, words)

	result, err := s.Search(context.Background(), "the", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty result, got %d", len(result))
	}
}

func TestSearch_WordsError(t *testing.T) {
	words := &mockWords{err: errors.New("fail")}
	s := NewService(testLogger(), &mockDB{}, words)

	_, err := s.Search(context.Background(), "test", 10)
	if err == nil {
		t.Error("expected error")
	}
}

func TestSearch_DBError(t *testing.T) {
	db := &mockDB{searchErr: errors.New("db fail")}
	words := &mockWords{words: []string{"test"}}
	s := NewService(testLogger(), db, words)

	_, err := s.Search(context.Background(), "test", 10)
	if err == nil {
		t.Error("expected error")
	}
}

func TestSearchIndex_Success(t *testing.T) {
	words := &mockWords{words: []string{"cat"}}
	s := NewService(testLogger(), &mockDB{}, words)

	// Build index first
	s.indexMu.Lock()
	s.index = map[string][]int{"cat": {1, 2}}
	s.comics = map[int]Comics{1: {ID: 1, URL: "u1"}, 2: {ID: 2, URL: "u2"}}
	s.indexMu.Unlock()

	result, err := s.SearchIndex(context.Background(), "cat", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 results, got %d", len(result))
	}
}

func TestSearchIndex_EmptyWords(t *testing.T) {
	words := &mockWords{words: []string{}}
	s := NewService(testLogger(), &mockDB{}, words)

	result, err := s.SearchIndex(context.Background(), "the", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty result, got %d", len(result))
	}
}

func TestSearchIndex_EmptyIndex(t *testing.T) {
	words := &mockWords{words: []string{"cat"}}
	s := NewService(testLogger(), &mockDB{}, words)

	result, err := s.SearchIndex(context.Background(), "cat", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 0 {
		t.Errorf("expected empty result, got %d", len(result))
	}
}

func TestSearchIndex_NoMatch(t *testing.T) {
	words := &mockWords{words: []string{"dog"}}
	s := NewService(testLogger(), &mockDB{}, words)

	s.indexMu.Lock()
	s.index = map[string][]int{"cat": {1}}
	s.comics = map[int]Comics{1: {ID: 1, URL: "u1"}}
	s.indexMu.Unlock()

	result, err := s.SearchIndex(context.Background(), "dog", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 0 {
		t.Errorf("expected 0 results, got %d", len(result))
	}
}

func TestSearchIndex_Limit(t *testing.T) {
	words := &mockWords{words: []string{"cat"}}
	s := NewService(testLogger(), &mockDB{}, words)

	s.indexMu.Lock()
	s.index = map[string][]int{"cat": {1, 2, 3}}
	s.comics = map[int]Comics{1: {ID: 1, URL: "u1"}, 2: {ID: 2, URL: "u2"}, 3: {ID: 3, URL: "u3"}}
	s.indexMu.Unlock()

	result, err := s.SearchIndex(context.Background(), "cat", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2 results, got %d", len(result))
	}
}

func TestSearchIndex_ScoreOrdering(t *testing.T) {
	words := &mockWords{words: []string{"cat", "dog"}}
	s := NewService(testLogger(), &mockDB{}, words)

	s.indexMu.Lock()
	s.index = map[string][]int{
		"cat": {1, 2},
		"dog": {2},
	}
	s.comics = map[int]Comics{1: {ID: 1, URL: "u1"}, 2: {ID: 2, URL: "u2"}}
	s.indexMu.Unlock()

	result, err := s.SearchIndex(context.Background(), "cat dog", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 results, got %d", len(result))
	}
	// comic 2 matches both words, should be first
	if result[0].ID != 2 {
		t.Errorf("expected comic 2 first (higher score), got %d", result[0].ID)
	}
}

func TestBuildIndex_Success(t *testing.T) {
	db := &mockDB{allResult: []ComicsWithWords{
		{ID: 1, URL: "u1", Words: []string{"cat", "dog"}},
		{ID: 2, URL: "u2", Words: []string{"cat"}},
	}}
	s := NewService(testLogger(), db, &mockWords{})

	err := s.BuildIndex(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	s.indexMu.RLock()
	defer s.indexMu.RUnlock()
	if len(s.comics) != 2 {
		t.Errorf("expected 2 comics in index, got %d", len(s.comics))
	}
	if len(s.index["cat"]) != 2 {
		t.Errorf("expected 2 comics for 'cat', got %d", len(s.index["cat"]))
	}
}

func TestBuildIndex_DBError(t *testing.T) {
	db := &mockDB{allErr: errors.New("fail")}
	s := NewService(testLogger(), db, &mockWords{})

	err := s.BuildIndex(context.Background())
	if err == nil {
		t.Error("expected error")
	}
}

func TestResetIndex(t *testing.T) {
	s := NewService(testLogger(), &mockDB{}, &mockWords{})
	s.indexMu.Lock()
	s.index = map[string][]int{"cat": {1}}
	s.comics = map[int]Comics{1: {ID: 1, URL: "u1"}}
	s.indexMu.Unlock()

	s.ResetIndex()

	s.indexMu.RLock()
	defer s.indexMu.RUnlock()
	if len(s.index) != 0 {
		t.Errorf("expected empty index, got %d entries", len(s.index))
	}
	if len(s.comics) != 0 {
		t.Errorf("expected empty comics, got %d entries", len(s.comics))
	}
}
