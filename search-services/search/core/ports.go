package core

import "context"

type Searcher interface {
	Search(ctx context.Context, phrase string, limit int) ([]Comics, error)
	SearchIndex(ctx context.Context, phrase string, limit int) ([]Comics, error)
}

type DB interface {
	Search(ctx context.Context, words []string, limit int) ([]Comics, error)
	AllComicsWithWords(ctx context.Context) ([]ComicsWithWords, error)
}

type Words interface {
	Norm(ctx context.Context, phrase string) ([]string, error)
}

type Indexer interface {
	Build(ctx context.Context) error
	Search(words []string, limit int) []Comics
}
