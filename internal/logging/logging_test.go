package logging

import (
	"os"
	"strings"
	"testing"
)

func TestInitWritesLogFile(t *testing.T) {
	path := t.TempDir() + "/test.log"
	logger, closeFn, err := Init("info", path)
	if err != nil {
		t.Fatal(err)
	}
	defer closeFn()
	logger.Info("hello")
	// ensure flushed
	closeFn()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "hello") {
		t.Fatalf("expected hello in log, got: %s", string(data))
	}
}

func TestLevelFiltering(t *testing.T) {
	path := t.TempDir() + "/test.log"
	logger, closeFn, err := Init("warn", path)
	if err != nil {
		t.Fatal(err)
	}
	logger.Debug("hidden")
	logger.Warn("visible")
	closeFn()
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), "hidden") {
		t.Fatal("debug should be filtered at warn level")
	}
	if !strings.Contains(string(data), "visible") {
		t.Fatal("warn should be logged")
	}
}