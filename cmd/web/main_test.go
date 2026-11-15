package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLogger(t *testing.T) {
	path := filepath.Join(t.TempDir(), "server.log")
	logger, closeLog, err := newLogger(path)
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("started")
	closeLog()
	logger, closeLog, err = newLogger(path)
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("reopened")
	closeLog()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "started") || !strings.Contains(string(data), "reopened") {
		t.Fatal("reopening the logger lost earlier messages")
	}
	if _, _, err := newLogger(filepath.Join(path, "invalid")); err == nil {
		t.Fatal("invalid log location accepted")
	}
}
