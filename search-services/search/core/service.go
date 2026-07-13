package core

import (
	"context"
	"log/slog"
	"sort"
	"sync"
)

type Service struct {
	log   *slog.Logger
	db    DB
	words Words

	indexMu sync.RWMutex
	index   map[string][]int
	comics  map[int]Comics
}

func NewService(log *slog.Logger, db DB, words Words) *Service {
	return &Service{
		log:    log,
		db:     db,
		words:  words,
		index:  make(map[string][]int),
		comics: make(map[int]Comics),
	}
}

func (s *Service) Search(ctx context.Context, phrase string, limit int) ([]Comics, error) {
	words, err := s.words.Norm(ctx, phrase)
	if err != nil {
		return nil, err
	}

	if len(words) == 0 {
		return []Comics{}, nil
	}

	comics, err := s.db.Search(ctx, words, limit)
	if err != nil {
		return nil, err
	}

	return comics, nil
}

func (s *Service) SearchIndex(ctx context.Context, phrase string, limit int) ([]Comics, error) {
	words, err := s.words.Norm(ctx, phrase)
	if err != nil {
		return nil, err
	}

	if len(words) == 0 {
		return []Comics{}, nil
	}

	return s.searchInIndex(words, limit), nil
}

func (s *Service) searchInIndex(words []string, limit int) []Comics {
	s.indexMu.RLock()
	defer s.indexMu.RUnlock()

	if len(s.index) == 0 {
		return []Comics{}
	}

	scores := make(map[int]int)
	for _, word := range words {
		if ids, ok := s.index[word]; ok {
			for _, id := range ids {
				scores[id]++
			}
		}
	}

	if len(scores) == 0 {
		return []Comics{}
	}

	type scored struct {
		id    int
		score int
	}
	var results []scored
	for id, score := range scores {
		results = append(results, scored{id: id, score: score})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].score != results[j].score {
			return results[i].score > results[j].score
		}
		return results[i].id < results[j].id
	})

	if limit > len(results) {
		limit = len(results)
	}

	comics := make([]Comics, limit)
	for i := 0; i < limit; i++ {
		comics[i] = s.comics[results[i].id]
	}

	return comics
}

func (s *Service) ResetIndex() {
	s.indexMu.Lock()
	s.index = make(map[string][]int)
	s.comics = make(map[int]Comics)
	s.indexMu.Unlock()
	s.log.Info("index reset")
}

func (s *Service) BuildIndex(ctx context.Context) error {
	s.log.Info("building index")

	allComics, err := s.db.AllComicsWithWords(ctx)
	if err != nil {
		return err
	}

	newIndex := make(map[string][]int)
	newComics := make(map[int]Comics)

	for _, c := range allComics {
		newComics[c.ID] = Comics{ID: c.ID, URL: c.URL}
		for _, word := range c.Words {
			newIndex[word] = append(newIndex[word], c.ID)
		}
	}

	s.indexMu.Lock()
	s.index = newIndex
	s.comics = newComics
	s.indexMu.Unlock()

	s.log.Info("index built", "comics", len(newComics), "words", len(newIndex))
	return nil
}
