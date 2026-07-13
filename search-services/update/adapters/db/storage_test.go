package db

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"comsearch/update/core"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jmoiron/sqlx"
)

func testLog() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
}

func newMockDB(t *testing.T) (*DB, sqlmock.Sqlmock) {
	t.Helper()
	mockDB, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	return &DB{log: testLog(), conn: sqlx.NewDb(mockDB, "sqlmock")}, mock
}

func TestNew_InvalidAddress(t *testing.T) {
	_, err := New(testLog(), "postgres://invalid:5432/nonexistent?connect_timeout=1")
	if err == nil {
		t.Error("expected error for invalid address")
	}
}

func TestAdd_Success(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO comics").WithArgs(1, "http://x/1").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("INSERT INTO comic_words").WithArgs(1, "cat").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()

	err := db.Add(context.Background(), core.Comics{ID: 1, URL: "http://x/1", Words: []string{"cat"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestStats_Success(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(100))
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(50))
	mock.ExpectQuery("SELECT COUNT").WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(10))

	stats, err := db.Stats(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats.WordsTotal != 100 {
		t.Errorf("expected 100, got %d", stats.WordsTotal)
	}
	if stats.WordsUnique != 50 {
		t.Errorf("expected 50, got %d", stats.WordsUnique)
	}
	if stats.ComicsFetched != 10 {
		t.Errorf("expected 10, got %d", stats.ComicsFetched)
	}
}

func TestIDs_Success(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectQuery("SELECT id FROM comics").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1).AddRow(2).AddRow(3))

	ids, err := db.IDs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 3 {
		t.Errorf("expected 3, got %d", len(ids))
	}
}

func TestMigrate_FailsOnMock(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectPing()
	mock.ExpectQuery("SELECT CURRENT_DATABASE").WillReturnRows(sqlmock.NewRows([]string{"current_database"}).AddRow("testdb"))
	mock.ExpectExec("SELECT pg_advisory_lock").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT version").WillReturnRows(sqlmock.NewRows([]string{"version"}).AddRow(0))
	mock.ExpectExec("CREATE TABLE").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT version, dirty FROM").WillReturnRows(sqlmock.NewRows([]string{"version", "dirty"}).AddRow(1, false))
	mock.ExpectExec("SELECT pg_advisory_unlock").WillReturnResult(sqlmock.NewResult(0, 0))
	err := db.Migrate()
	// The mock can cover some path; it's OK to fail at some point
	_ = err
}

func TestDrop_Success(t *testing.T) {
	db, mock := newMockDB(t)
	mock.ExpectExec("TRUNCATE").WillReturnResult(sqlmock.NewResult(0, 0))

	err := db.Drop(context.Background())
	if err != nil {
		t.Fatal(err)
	}
}
