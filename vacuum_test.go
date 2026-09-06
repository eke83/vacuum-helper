package main

import (
	"context"
	"strings"
	"testing"
)

func TestParseArgsDefaults(t *testing.T) {
	cfg, err := parseArgs([]string{"app.db"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.dbPath != "app.db" || cfg.pages != 200 || cfg.sqliteBin != "sqlite3" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestParseArgsFlags(t *testing.T) {
	cfg, err := parseArgs([]string{"--json", "app.db", "--pages", "50", "--sqlite=/opt/sqlite3"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.jsonOut || cfg.pages != 50 || cfg.sqliteBin != "/opt/sqlite3" {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}

func TestParseArgsRejectsBadPages(t *testing.T) {
	if _, err := parseArgs([]string{"app.db", "--pages", "0"}); err == nil {
		t.Fatal("expected error for zero pages")
	}
	if _, err := parseArgs([]string{"app.db", "--pages", "many"}); err == nil {
		t.Fatal("expected error for non-integer pages")
	}
}

func TestParsePragmaValues(t *testing.T) {
	values, err := parsePragmaValues("4096\n100\n40\n2\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 4 || values[0] != 4096 || values[3] != 2 {
		t.Fatalf("unexpected values: %v", values)
	}
}

type fakeRunner struct {
	outputs []string
	calls   []string
}

func (f *fakeRunner) Run(ctx context.Context, dbPath, sql string) (string, error) {
	f.calls = append(f.calls, sql)
	if len(f.outputs) == 0 {
		return "", nil
	}
	out := f.outputs[0]
	f.outputs = f.outputs[1:]
	return out, nil
}

func TestInspectAndVacuum(t *testing.T) {
	fake := &fakeRunner{outputs: []string{
		"4096\n100\n40\n2\n",
		"",
		"4096\n100\n12\n2\n",
	}}
	rep, err := inspectAndVacuum(context.Background(), "app.db", 200, fake)
	if err != nil {
		t.Fatal(err)
	}
	if rep.FreedPages != 28 {
		t.Fatalf("freed pages = %d, want 28", rep.FreedPages)
	}
	if len(fake.calls) != 3 || !strings.Contains(fake.calls[1], "incremental_vacuum(200)") {
		t.Fatalf("unexpected calls: %v", fake.calls)
	}
}

func TestInspectAndVacuumRejectsMode(t *testing.T) {
	fake := &fakeRunner{outputs: []string{"4096\n100\n40\n0\n"}}
	_, err := inspectAndVacuum(context.Background(), "app.db", 200, fake)
	if err == nil || !strings.Contains(err.Error(), "auto_vacuum") {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(fake.calls) != 1 {
		t.Fatalf("expected one call, got %v", fake.calls)
	}
}
