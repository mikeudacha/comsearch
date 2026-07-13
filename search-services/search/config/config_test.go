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
search_address: ":9090"
db_address: "postgres://localhost/test"
words_address: "words:8080"
index_ttl: 30s
broker_address: "nats://localhost:4222"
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
	if cfg.Address != ":9090" {
		t.Errorf("expected :9090, got %s", cfg.Address)
	}
	if cfg.BrokerAddress != "nats://localhost:4222" {
		t.Errorf("expected nats://localhost:4222, got %s", cfg.BrokerAddress)
	}
}

func TestMustLoad_FromEnv(t *testing.T) {
	t.Setenv("LOG_LEVEL", "INFO")
	t.Setenv("SEARCH_ADDRESS", ":7070")
	t.Setenv("DB_ADDRESS", "postgres://test")
	t.Setenv("WORDS_ADDRESS", "w:80")
	t.Setenv("BROKER_ADDRESS", "nats://test:4222")

	cfg := MustLoad("nonexistent.yaml")
	if cfg.LogLevel != "INFO" {
		t.Errorf("expected INFO, got %s", cfg.LogLevel)
	}
}
