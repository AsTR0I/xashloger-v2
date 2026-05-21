package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type dailyHandler struct {
	state *handlerState

	level         slog.Level
	logsDir       string
	retentionDays int
	console       io.Writer

	attrs []slog.Attr
}

func newDailyHandler(
	logsDir string,
	level slog.Level,
	retentionDays int,
	console io.Writer,
) (*dailyHandler, error) {

	h := &dailyHandler{
		state: &handlerState{},

		level:         level,
		logsDir:       logsDir,
		retentionDays: retentionDays,
		console:       console,
	}

	if err := h.rotateIfNeeded(time.Now()); err != nil {
		return nil, err
	}

	return h, nil
}

func (h *dailyHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level
}

func (h *dailyHandler) Handle(_ context.Context, r slog.Record) error {
	h.state.mu.Lock()
	defer h.state.mu.Unlock()

	if err := h.rotateIfNeeded(r.Time); err != nil {
		return err
	}

	record := slog.NewRecord(
		r.Time,
		r.Level,
		r.Message,
		r.PC,
	)

	for _, attr := range h.attrs {
		record.AddAttrs(attr)
	}

	r.Attrs(func(a slog.Attr) bool {
		record.AddAttrs(a)
		return true
	})

	consoleLine := formatRecord(record, true)

	if _, err := h.console.Write([]byte(consoleLine)); err != nil {
		return err
	}

	if h.state.file != nil {
		fileLine := formatRecord(record, false)

		if _, err := h.state.file.Write([]byte(fileLine)); err != nil {
			return err
		}
	}

	return nil
}

func (h *dailyHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	newAttrs := make([]slog.Attr, 0, len(h.attrs)+len(attrs))
	newAttrs = append(newAttrs, h.attrs...)
	newAttrs = append(newAttrs, attrs...)

	return &dailyHandler{
		state: h.state,

		level:         h.level,
		logsDir:       h.logsDir,
		retentionDays: h.retentionDays,
		console:       h.console,

		attrs: newAttrs,
	}
}

func (h *dailyHandler) WithGroup(name string) slog.Handler {
	return h
}

func (h *dailyHandler) rotateIfNeeded(t time.Time) error {
	date := t.Format("2006-01-02")

	if h.state.date == date && h.state.file != nil {
		return nil
	}

	if h.state.file != nil {
		_ = h.state.file.Close()
		h.state.file = nil
	}

	if err := os.MkdirAll(h.logsDir, 0o755); err != nil {
		return err
	}

	path := filepath.Join(h.logsDir, date+".log")

	file, err := os.OpenFile(
		path,
		os.O_CREATE|os.O_APPEND|os.O_WRONLY,
		0o644,
	)
	if err != nil {
		return err
	}

	h.state.file = file
	h.state.date = date

	h.cleanupOldLogs(t)

	return nil
}

func (h *dailyHandler) cleanupOldLogs(now time.Time) {
	if h.retentionDays <= 0 {
		return
	}

	entries, err := os.ReadDir(h.logsDir)
	if err != nil {
		return
	}

	cutoff := now.AddDate(0, 0, -h.retentionDays)

	currentLog := h.state.date + ".log"

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()

		if name == currentLog {
			continue
		}

		if !strings.HasSuffix(name, ".log") {
			continue
		}

		base := strings.TrimSuffix(name, ".log")

		t, err := time.Parse("2006-01-02", base)
		if err != nil {
			continue
		}

		if t.Before(cutoff) {
			_ = os.Remove(filepath.Join(h.logsDir, name))
		}
	}
}
