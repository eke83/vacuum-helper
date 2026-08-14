package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type config struct {
	dbPath    string
	pages     int
	jsonOut   bool
	sqliteBin string
	help      bool
}

const usageText = `usage: vac <database.db> [--pages N] [--json] [--sqlite PATH]

Run a bounded SQLite incremental vacuum and report page counts before and after.
The database must use PRAGMA auto_vacuum=INCREMENTAL.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, "vac:", err)
		return 2
	}
	if cfg.help {
		fmt.Fprint(stdout, usageText)
		return 0
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	report, err := inspectAndVacuum(ctx, cfg.dbPath, cfg.pages, execRunner{binary: cfg.sqliteBin})
	if err != nil {
		fmt.Fprintln(stderr, "vac:", err)
		return 1
	}
	if cfg.jsonOut {
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			fmt.Fprintln(stderr, "vac:", err)
			return 1
		}
		return 0
	}
	printReport(stdout, report)
	return 0
}

func parseArgs(args []string) (config, error) {
	cfg := config{pages: 200, sqliteBin: "sqlite3"}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			cfg.help = true
		case arg == "--json":
			cfg.jsonOut = true
		case arg == "--pages":
			i++
			if i >= len(args) {
				return cfg, fmt.Errorf("--pages needs a value")
			}
			n, err := strconv.Atoi(args[i])
			if err != nil {
				return cfg, fmt.Errorf("--pages must be an integer")
			}
			cfg.pages = n
		case strings.HasPrefix(arg, "--pages="):
			n, err := strconv.Atoi(strings.TrimPrefix(arg, "--pages="))
			if err != nil {
				return cfg, fmt.Errorf("--pages must be an integer")
			}
			cfg.pages = n
		case arg == "--sqlite":
			i++
			if i >= len(args) {
				return cfg, fmt.Errorf("--sqlite needs a value")
			}
			cfg.sqliteBin = args[i]
		case strings.HasPrefix(arg, "--sqlite="):
			cfg.sqliteBin = strings.TrimPrefix(arg, "--sqlite=")
		case strings.HasPrefix(arg, "-"):
			return cfg, fmt.Errorf("unknown option %q", arg)
		default:
			if cfg.dbPath != "" {
				return cfg, fmt.Errorf("multiple database paths")
			}
			cfg.dbPath = arg
		}
	}
	if cfg.help {
		return cfg, nil
	}
	if cfg.dbPath == "" {
		return cfg, fmt.Errorf("database path is required")
	}
	if cfg.pages <= 0 {
		return cfg, fmt.Errorf("--pages must be positive")
	}
	if cfg.sqliteBin == "" {
		return cfg, fmt.Errorf("--sqlite must not be empty")
	}
	return cfg, nil
}
