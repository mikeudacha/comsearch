package db

import (
	"context"
	"log/slog"

	"comsearch/search/core"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
)

type DB struct {
	log  *slog.Logger
	conn *sqlx.DB
}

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

func (db *DB) Search(ctx context.Context, words []string, limit int) ([]core.Comics, error) {
	query := `
		SELECT c.id, c.url, COUNT(*) as score
		FROM comics c
		JOIN comic_words cw ON c.id = cw.comic_id
		WHERE cw.word = ANY($1)
		GROUP BY c.id, c.url
		ORDER BY score DESC, c.id ASC
		LIMIT $2
	`

	type row struct {
		ID    int    `db:"id"`
		URL   string `db:"url"`
		Score int    `db:"score"`
	}

	var rows []row
	if err := db.conn.SelectContext(ctx, &rows, query, pq.Array(words), limit); err != nil {
		return nil, err
	}

	comics := make([]core.Comics, len(rows))
	for i, r := range rows {
		comics[i] = core.Comics{
			ID:  r.ID,
			URL: r.URL,
		}
	}

	return comics, nil
}

func (db *DB) AllComicsWithWords(ctx context.Context) ([]core.ComicsWithWords, error) {
	query := `
		SELECT c.id, c.url, ARRAY_AGG(cw.word) as words
		FROM comics c
		JOIN comic_words cw ON c.id = cw.comic_id
		GROUP BY c.id, c.url
	`

	type row struct {
		ID    int            `db:"id"`
		URL   string         `db:"url"`
		Words pq.StringArray `db:"words"`
	}

	var rows []row
	if err := db.conn.SelectContext(ctx, &rows, query); err != nil {
		return nil, err
	}

	result := make([]core.ComicsWithWords, len(rows))
	for i, r := range rows {
		result[i] = core.ComicsWithWords{
			ID:    r.ID,
			URL:   r.URL,
			Words: r.Words,
		}
	}

	return result, nil
}
