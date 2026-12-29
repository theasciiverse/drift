package engine

import (
	"io"
	"log/slog"
	"os"
	"strings"
)

// session is the log: with LOG_LEVEL set (debug, info, warn, error) the events
// of a session go to stderr, for example
//
//	LOG_LEVEL=info drift --showcase 2>drift.log
var session = openLog(os.Getenv("LOG_LEVEL"), os.Stderr)

func openLog(name string, w io.Writer) *slog.Logger {
	var level slog.Level
	if name == "" || level.UnmarshalText([]byte(strings.ToUpper(name))) != nil {
		return slog.New(slog.DiscardHandler)
	}
	return slog.New(slog.NewTextHandler(w, &slog.HandlerOptions{Level: level}))
}
