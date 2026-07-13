package db

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
)

func testLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func newMockDB(t *testing.T) (*DB, sqlmock.Sqlmock) {
	t.Helper()
	mockConn, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	return &DB{log: testLog(), conn: sqlx.NewDb(mockConn, "sqlmock")}, mock
}

func TestNew_InvalidAddress(t *testing.T) {
	_, err := New(testLog(), "postgres://invalid:5432/nonexistent?connect_timeout=1")
	if err == nil {
		t.Error("expected error for invalid address")
	}
}

func TestSearch_Success(t *testing.T) {
	db, mock := newMockDB(t)
	rows := sqlmock.NewRows([]string{"id", "url", "score"}).
		AddRow(1, "http://x/1", 5).
		AddRow(2, "http://x/2", 3)
	mock.ExpectQuery("SELECT").WillReturnRows(rows)

	comics, err := db.Search(context.Background(), []string{"cat"}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(comics) != 2 {
		t.Errorf("expected 2, got %d", len(comics))
	}
	if comics[0].ID != 1 {
		t.Errorf("expected 1, got %d", comics[0].ID)
	}
}

func TestAllComicsWithWords_Success(t *testing.T) {
	db, mock := newMockDB(t)
	rows := sqlmock.NewRows([]string{"id", "url", "words"}).
		AddRow(1, "http://x/1", "{cat,dog}").
		AddRow(2, "http://x/2", "{fish}")
	mock.ExpectQuery("SELECT").WillReturnRows(rows)

	result, err := db.AllComicsWithWords(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Errorf("expected 2, got %d", len(result))
	}
	if len(result[0].Words) != 2 {
		t.Errorf("expected 2 words for comic 1, got %d", len(result[0].Words))
	}
}
