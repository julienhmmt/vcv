package logger

import (
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Logger is the application-wide logger type, aliased to zerolog.Logger.
// This allows other packages to depend only on vcv/internal/logger instead of importing zerolog directly.
type Logger = zerolog.Logger

// consoleTimeFormat is the timestamp layout used by the console (non-JSON) writer.
const consoleTimeFormat = "2006-01-02 15:04:05"

var (
	mu      sync.Mutex
	current atomic.Pointer[zerolog.Logger]
	logFile *os.File
)

func init() {
	zerolog.TimeFieldFormat = time.RFC3339Nano
	l := log.Logger
	current.Store(&l)
}

// newConsoleWriter returns a console writer for the given destination.
func newConsoleWriter(out io.Writer, noColor bool) zerolog.ConsoleWriter {
	return zerolog.ConsoleWriter{Out: out, TimeFormat: consoleTimeFormat, NoColor: noColor}
}

// appendStdoutWriter appends the stdout writer (JSON or console) to writers.
func appendStdoutWriter(writers []io.Writer, format string) []io.Writer {
	if format == "json" {
		return append(writers, os.Stdout)
	}
	return append(writers, newConsoleWriter(os.Stdout, false))
}

// appendFileWriter appends the log-file writer (JSON or console) to writers,
// recording a deferred warning when the file cannot be used.
func appendFileWriter(writers []io.Writer, deferredWarnings []string, logFilePath string, format string) ([]io.Writer, []string, *os.File) {
	if logFilePath == "" {
		return writers, append(deferredWarnings, "LOG_OUTPUT requires a file but LOG_FILE_PATH is not set; disabling file logging"), nil
	}
	file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		return writers, append(deferredWarnings, fmt.Sprintf("Failed to open log file '%s', disabling file logging: %v", logFilePath, err)), nil
	}
	if format == "json" {
		return append(writers, file), deferredWarnings, file
	}
	return append(writers, newConsoleWriter(file, true)), deferredWarnings, file
}

// Options configures the logger. Empty fields fall back to stdout / console.
type Options struct {
	Level    string
	Format   string // "json" or "console"
	Output   string // "stdout", "file" or "both"
	FilePath string
}

// settingOrEnv returns the environment variable when set, otherwise the
// configured value, so an operator can override the settings file per process.
func settingOrEnv(envKey, configured string) string {
	if value := strings.TrimSpace(os.Getenv(envKey)); value != "" {
		return value
	}
	return strings.TrimSpace(configured)
}

// InitWithOptions initializes the logger from the application settings.
// LOG_OUTPUT, LOG_FORMAT and LOG_FILE_PATH take precedence when set;
// LOG_LEVEL is used as a fallback when options.Level is empty.
func InitWithOptions(options Options) {
	level := strings.TrimSpace(options.Level)
	if level == "" {
		level = strings.TrimSpace(os.Getenv("LOG_LEVEL"))
	}
	if level == "" {
		level = "info"
	}

	outputMode := strings.ToLower(settingOrEnv("LOG_OUTPUT", options.Output))
	if outputMode == "" {
		outputMode = "stdout"
	}

	deferredWarnings := make([]string, 0, 3)

	format := strings.ToLower(settingOrEnv("LOG_FORMAT", options.Format))
	if format == "" {
		format = "console"
	} else if format != "json" && format != "console" {
		deferredWarnings = append(deferredWarnings, fmt.Sprintf("Invalid log format '%s', defaulting to 'console'", format))
		format = "console"
	}

	logFilePath := settingOrEnv("LOG_FILE_PATH", options.FilePath)

	stdoutEnabled := outputMode == "stdout" || outputMode == "both"
	fileEnabled := outputMode == "file" || outputMode == "both"

	writers := make([]io.Writer, 0, 2)

	// Configure stdout writer
	if stdoutEnabled {
		writers = appendStdoutWriter(writers, format)
	}

	// Configure file writer if requested
	var newFile *os.File
	if fileEnabled {
		writers, deferredWarnings, newFile = appendFileWriter(writers, deferredWarnings, logFilePath, format)
		if newFile == nil {
			fileEnabled = false
			logFilePath = ""
		}
	}

	// Fallback: if no writers configured, use stdout console
	if len(writers) == 0 {
		writers = append(writers, newConsoleWriter(os.Stdout, false))
		deferredWarnings = append(deferredWarnings, "No valid log output configured, falling back to stdout console")
		stdoutEnabled = true
		fileEnabled = false
		logFilePath = ""
	}

	var output io.Writer
	if len(writers) == 1 {
		output = writers[0]
	} else {
		output = zerolog.MultiLevelWriter(writers...)
	}

	// Set log level, defaulting to InfoLevel if parsing fails.
	lvl, levelErr := zerolog.ParseLevel(strings.ToLower(level))
	if levelErr != nil {
		lvl = zerolog.InfoLevel
	}

	newLogger := zerolog.New(zerolog.SyncWriter(output)).With().Timestamp().Logger().Level(lvl)

	mu.Lock()
	zerolog.SetGlobalLevel(lvl)
	current.Store(&newLogger)
	log.Logger = newLogger
	oldFile := logFile
	logFile = newFile
	mu.Unlock()

	if oldFile != nil {
		_ = oldFile.Close()
	}

	if levelErr != nil {
		newLogger.Warn().Str("log_level_in", level).Msg("Invalid log level, defaulting to 'info'")
	}

	// Log any deferred warnings about configuration
	for _, msg := range deferredWarnings {
		newLogger.Warn().Msg(msg)
	}

	newLogger.Info().
		Str("level", lvl.String()).
		Str("output_mode", outputMode).
		Str("format", format).
		Bool("stdout_enabled", stdoutEnabled).
		Bool("file_enabled", fileEnabled).
		Str("log_file_path", logFilePath).
		Msg("Logger initialized")
}

// Get returns a pointer to the configured logger instance.
func Get() *zerolog.Logger {
	return current.Load()
}

// Close closes any open log file handle managed by the logger.
func Close() error {
	mu.Lock()
	f := logFile
	logFile = nil
	mu.Unlock()
	if f == nil {
		return nil
	}
	return f.Close()
}

// SetOutput changes the destination for log output.
// This is useful for redirecting logs to a file or a buffer during testing.
// Writes are serialized: vaults are listed, and logged, concurrently.
func SetOutput(w io.Writer) {
	mu.Lock()
	defer mu.Unlock()
	base := current.Load()
	var l zerolog.Logger
	if base != nil {
		l = base.Output(zerolog.SyncWriter(w))
	} else {
		l = zerolog.New(zerolog.SyncWriter(w)).With().Timestamp().Logger()
	}
	current.Store(&l)
	log.Logger = l
}

// Event is an alias for zerolog.Event to allow building log entries without importing zerolog.
type Event = zerolog.Event

// HTTPEvent logs HTTP request events with standardized fields.
func HTTPEvent(method, path string, status int, durationMs float64) *zerolog.Event {
	return Get().Info().
		Str("event_category", "http").
		Str("method", method).
		Str("path", path).
		Int("status", status).
		Float64("duration_ms", durationMs)
}

// HTTPError logs HTTP error events.
func HTTPError(method, path string, status int, err error) *zerolog.Event {
	return Get().Error().
		Str("event_category", "http").
		Str("method", method).
		Str("path", path).
		Int("status", status).
		Err(err)
}

// PanicEvent logs panic recovery events.
func PanicEvent(err any, stack string) *zerolog.Event {
	return Get().Error().
		Str("event_category", "panic").
		Interface("error", err).
		Str("stack", stack)
}
