# vacuum-helper

A small Go CLI for SQLite incremental vacuum. It reads page size, page count, and freelist count before and after a bounded `PRAGMA incremental_vacuum(N)` run, then prints a report. The database must already use `auto_vacuum=INCREMENTAL`.

```sh
go run . app.db --pages 200
```

Use `--json` for machine-readable output. The tool shells out to the `sqlite3` command-line binary; it has no cgo or third-party Go dependencies.

Tests: `go test ./...`
