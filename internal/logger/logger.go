package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

var (
	Log       *ZLogger
	Verbosity int
)

// ZLogger is a wrapper around zerolog to mimic zap's SugaredLogger API
// to maintain compatibility with existing codebase
type ZLogger struct {
	l zerolog.Logger
}

// Init initializes the global logger using zerolog.
func Init(v int) error {
	Verbosity = v

	// Configure zerolog console writer
	output := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: time.RFC3339,
	}

	// Default to Warn level (ERROR / WARN)
	level := zerolog.WarnLevel

	if Verbosity == 1 {
		level = zerolog.InfoLevel
	} else if Verbosity == 2 {
		level = zerolog.DebugLevel
	} else if Verbosity >= 3 {
		level = zerolog.TraceLevel
	}

	zerolog.SetGlobalLevel(level)
	l := zerolog.New(output).With().Timestamp().Caller().Logger()

	Log = &ZLogger{l: l}

	return nil
}

// Sync is a no-op for zerolog, kept for compatibility.
func Sync() {}

// argsToMap converts alternating key-value pairs to a map for structured logging
func (z *ZLogger) argsToMap(args ...interface{}) map[string]interface{} {
	fields := make(map[string]interface{})
	for i := 0; i < len(args); i += 2 {
		if i+1 < len(args) {
			key, ok := args[i].(string)
			if !ok {
				key = "unknown_key"
			}
			fields[key] = args[i+1]
		}
	}
	return fields
}

func (z *ZLogger) Info(msg string) {
	z.l.Info().Msg(msg)
}

func (z *ZLogger) Infow(msg string, keysAndValues ...interface{}) {
	z.l.Info().Fields(z.argsToMap(keysAndValues...)).Msg(msg)
}

func (z *ZLogger) Debugw(msg string, keysAndValues ...interface{}) {
	z.l.Debug().Fields(z.argsToMap(keysAndValues...)).Msg(msg)
}

func (z *ZLogger) Tracew(msg string, keysAndValues ...interface{}) {
	z.l.Trace().Fields(z.argsToMap(keysAndValues...)).Msg(msg)
}

func (z *ZLogger) Errorw(msg string, keysAndValues ...interface{}) {
	z.l.Error().Fields(z.argsToMap(keysAndValues...)).Msg(msg)
}
