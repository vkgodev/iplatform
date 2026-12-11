package logger

import (
	"fmt"
	"log/slog"
	"os"
)

// New создаёт slog.Logger.
//
//	level:  debug|info|warn|error
//	format: text|json
func New(level, format string) (*slog.Logger, error) {
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		return nil, fmt.Errorf("parse log level %q: %w", level, err)
	}

	opts := &slog.HandlerOptions{Level: lvl}

	var handler slog.Handler
	switch format {
	case "text":
		handler = slog.NewTextHandler(os.Stdout, opts)
	case "json":
		handler = slog.NewJSONHandler(os.Stdout, opts)
	default:
		return nil, fmt.Errorf("unknown log format %q (want text|json)", format)
	}

	return slog.New(handler), nil
}
