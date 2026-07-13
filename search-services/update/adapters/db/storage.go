package db

import (
	"context"
	"log/slog"

	"comsearch/update/core"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

type DB struct {
	log  *slog.Logger
	conn *sqlx.DB
}

const (
	insertComic = `INSERT INTO comics (id, url) VALUES ($1, $2) ON CONFLICT (id) DO NOTHING`
	insertWord  = `INSERT INTO comic_words (comic_id, word) VALUES ($1, $2) ON CONFLICT DO NOTHING`
)

func New(log *slog.Logger, address string) (*DB, error) {

	db, err := sqlx.Connect("pgx", address)
	if err != nil {
		log.Error("connection problem", "address", address, "error", err)
		return nil, err
	}

	return &DB{
		log:  log,
		conn: db,
	}, nil
}

func (db *DB) Add(ctx context.Context, comics core.Comics) error {
	tx, err := db.conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	_, err = tx.ExecContext(ctx, insertComic, comics.ID, comics.URL)
	if err != nil {
		return err
	}

	for _, word := range comics.Words {
		_, err = tx.ExecContext(ctx, insertWord, comics.ID, word)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (db *DB) Stats(ctx context.Context) (core.DBStats, error) {
	var stats core.DBStats

	err := db.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM comic_words`).Scan(&stats.WordsTotal)
	if err != nil {
		return core.DBStats{}, err
	}

	err = db.conn.QueryRowContext(ctx, `SELECT COUNT(DISTINCT word) FROM comic_words`).Scan(&stats.WordsUnique)
	if err != nil {
		return core.DBStats{}, err
	}

	err = db.conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM comics`).Scan(&stats.ComicsFetched)
	if err != nil {
		return core.DBStats{}, err
	}

	return stats, nil
}

func (db *DB) IDs(ctx context.Context) ([]int, error) {
	var ids []int
	err := db.conn.SelectContext(ctx, &ids, `SELECT id FROM comics`)
	return ids, err
}

func (db *DB) Drop(ctx context.Context) error {
	_, err := db.conn.ExecContext(ctx, `TRUNCATE comic_words, comics`)
	return err
}
