package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
)

type runner interface {
	Run(ctx context.Context, dbPath, sql string) (string, error)
}

type execRunner struct {
	binary string
}

func (e execRunner) Run(ctx context.Context, dbPath, sql string) (string, error) {
	cmd := exec.CommandContext(ctx, e.binary, dbPath, sql)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		detail := strings.TrimSpace(stderr.String())
		if detail == "" {
			detail = err.Error()
		}
		return "", fmt.Errorf("sqlite3 failed: %s", detail)
	}
	return stdout.String(), nil
}

type pageStats struct {
	PageSize      int `json:"page_size"`
	PageCount     int `json:"page_count"`
	FreelistCount int `json:"freelist_count"`
}

type report struct {
	Database       string    `json:"database"`
	RequestedPages int       `json:"requested_pages"`
	AutoVacuum     int       `json:"auto_vacuum"`
	Before         pageStats `json:"before"`
	After          pageStats `json:"after"`
	FreedPages     int       `json:"freed_pages"`
}

func inspectAndVacuum(ctx context.Context, dbPath string, pages int, r runner) (report, error) {
	if pages <= 0 {
		return report{}, fmt.Errorf("pages must be positive")
	}
	before, mode, err := loadStats(ctx, dbPath, r)
	if err != nil {
		return report{}, err
	}
	if mode != 2 {
		return report{}, fmt.Errorf("auto_vacuum is %d; set it to INCREMENTAL and run VACUUM once", mode)
	}
	if _, err := r.Run(ctx, dbPath, fmt.Sprintf("PRAGMA incremental_vacuum(%d);", pages)); err != nil {
		return report{}, err
	}
	after, _, err := loadStats(ctx, dbPath, r)
	if err != nil {
		return report{}, err
	}
	freed := before.FreelistCount - after.FreelistCount
	if freed < 0 {
		freed = 0
	}
	return report{
		Database:       dbPath,
		RequestedPages: pages,
		AutoVacuum:     mode,
		Before:         before,
		After:          after,
		FreedPages:     freed,
	}, nil
}

func loadStats(ctx context.Context, dbPath string, r runner) (pageStats, int, error) {
	out, err := r.Run(ctx, dbPath, "PRAGMA page_size; PRAGMA page_count; PRAGMA freelist_count; PRAGMA auto_vacuum;")
	if err != nil {
		return pageStats{}, 0, err
	}
	values, err := parsePragmaValues(out)
	if err != nil {
		return pageStats{}, 0, err
	}
	if len(values) != 4 {
		return pageStats{}, 0, fmt.Errorf("expected 4 pragma values, got %d", len(values))
	}
	return pageStats{
		PageSize:      values[0],
		PageCount:     values[1],
		FreelistCount: values[2],
	}, values[3], nil
}

func parsePragmaValues(out string) ([]int, error) {
	fields := strings.Fields(out)
	values := make([]int, 0, len(fields))
	for _, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("unexpected sqlite3 output %q", field)
		}
		values = append(values, n)
	}
	return values, nil
}

func printReport(w io.Writer, rep report) {
	fmt.Fprintf(w, "database: %s\n", rep.Database)
	fmt.Fprintf(w, "auto_vacuum: %d\n", rep.AutoVacuum)
	fmt.Fprintf(w, "requested pages: %d\n", rep.RequestedPages)
	fmt.Fprintf(w, "before: page_size=%d page_count=%d freelist=%d\n", rep.Before.PageSize, rep.Before.PageCount, rep.Before.FreelistCount)
	fmt.Fprintf(w, "after:  page_size=%d page_count=%d freelist=%d\n", rep.After.PageSize, rep.After.PageCount, rep.After.FreelistCount)
	fmt.Fprintf(w, "freed pages: %d\n", rep.FreedPages)
}
