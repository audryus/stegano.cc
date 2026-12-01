// Package logger wraps zerolog with a small leveled API.
package logger

import (
	"io"
	"os"
	"strings"

	"github.com/audryus/steganocc/config"
	"github.com/rs/zerolog"
)

// Log is the application logger.
type Log struct {
	base   zerolog.Logger // no caller info, used by the HTTP access log
	logger zerolog.Logger // adds the caller of Info/Debug/Warn/Error
}

// New builds a logger writing JSON to stdout at the configured level.
func New(cfg config.Config) *Log {
	return NewWithWriter(os.Stdout, cfg.Logger.Level)
}

// NewWithWriter builds a logger writing to w at the given level.
func NewWithWriter(w io.Writer, level string) *Log {
	base := zerolog.New(w).Level(ParseLevel(level)).With().Timestamp().Logger()
	return &Log{
		base: base,
		// +1 for Info/Debug/..., +1 for log()
		logger: base.With().CallerWithSkipFrameCount(zerolog.CallerSkipFrameCount + 2).Logger(),
	}
}

// ParseLevel maps a config string to a zerolog level, defaulting to info.
func ParseLevel(s string) zerolog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "error":
		return zerolog.ErrorLevel
	case "warn", "warning":
		return zerolog.WarnLevel
	case "debug":
		return zerolog.DebugLevel
	default:
		return zerolog.InfoLevel
	}
}

// Engine exposes the underlying zerolog logger (without caller info).
func (l *Log) Engine() *zerolog.Logger { return &l.base }

func (l *Log) Debug(msg string, args ...any) { l.log(l.logger.Debug(), msg, args) }
func (l *Log) Info(msg string, args ...any)  { l.log(l.logger.Info(), msg, args) }
func (l *Log) Warn(msg string, args ...any)  { l.log(l.logger.Warn(), msg, args) }
func (l *Log) Error(msg string, err error, args ...any) {
	l.log(l.logger.Error().Err(err), msg, args)
}

func (l *Log) log(e *zerolog.Event, msg string, args []any) {
	if len(args) == 0 {
		e.Msg(msg)
		return
	}
	e.Msgf(msg, args...)
}
