package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMetricsWriter_Dump(t *testing.T) {
	file := filepath.Join(t.TempDir(), "ssh_aegis.prom")
	w, err := NewMetricsWriter(file)
	if err != nil {
		t.Fatal(err)
	}

	if err := w.Dump(); err != nil {
		t.Fatalf("Dump() error = %v", err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "ssh_aegis_status") {
		t.Errorf("unexpected metrics content: %s", data)
	}
	if _, err := os.Stat(file + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("tmp file left behind: %v", err)
	}
}

func TestMetricsWriter_Dump_returnsErrorInsteadOfExiting(t *testing.T) {
	w, err := NewMetricsWriter(filepath.Join(t.TempDir(), "nonexistent", "ssh_aegis.prom"))
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Dump(); err == nil {
		t.Fatal("expected error for non-existent directory")
	}
}
