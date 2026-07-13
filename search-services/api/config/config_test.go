package config

import (
	"os"
	"testing"
)

func TestMustLoad_FromYaml(t *testing.T) {
	tmp, err := os.CreateTemp("", "config*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()

	_, err = tmp.WriteString(`
log_level: DEBUG
api_server:
  address: ":8080"
  timeout: 10s
search_concurrency: 5
search_rate: 100
words_address: "words:8080"
update_address: "update:8080"
search_address: "search:8080"
token_ttl: 1h
`)
	if err != nil {
		t.Fatal(err)
	}
	if err = tmp.Close(); err != nil {
		t.Fatal(err)
	}

	cfg := MustLoad(tmp.Name())
	if cfg.LogLevel != "DEBUG" {
		t.Errorf("expected DEBUG, got %s", cfg.LogLevel)
	}
	if cfg.SearchConcurrency != 5 {
		t.Errorf("expected 5, got %d", cfg.SearchConcurrency)
	}
}

func TestMustLoad_FromEnv(t *testing.T) {
	t.Setenv("LOG_LEVEL", "ERROR")
	t.Setenv("WORDS_ADDRESS", "w:80")
	t.Setenv("UPDATE_ADDRESS", "u:80")
	t.Setenv("SEARCH_ADDRESS", "s:80")

	cfg := MustLoad("nonexistent.yaml")
	if cfg.LogLevel != "ERROR" {
		t.Errorf("expected ERROR, got %s", cfg.LogLevel)
	}
}
