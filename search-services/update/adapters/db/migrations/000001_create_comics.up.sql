CREATE TABLE IF NOT EXISTS comics (
    id INTEGER PRIMARY KEY,
    url TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS comic_words (
    comic_id INTEGER NOT NULL REFERENCES comics(id) ON DELETE CASCADE,
    word TEXT NOT NULL,
    UNIQUE(comic_id, word)
);

CREATE INDEX IF NOT EXISTS idx_comic_words_word ON comic_words(word);