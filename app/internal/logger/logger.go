package logger

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Logger is the application-wide logger type, aliased to zerolog.Logger.
// This allows other packages to depend only on vcv/internal/logger instead of importing zerolog directly.
type Logger = zerolog.Logger

// consoleTimeFormat is the timestamp layout used by the console (non-JSON) writer.
const consoleTimeFormat = "2006-01-02 15:04:05"

// newConsoleWriter returns a console writer for the given destination.
func newConsoleWriter(out io.Writer) zerolog.ConsoleWriter {
	return zerolog.ConsoleWriter{Out: out, TimeFormat: consoleTimeFormat}
}

// appendStdoutWriter appends the stdout writer (JSON or console) to writers.
func appendStdoutWriter(writers []io.Writer, format string) []io.Writer {
	if format == "json" {
		return append(writers, os.Stdout)
	}
	return append(writers, newConsoleWriter(os.Stdout))
}

// appendFileWriter appends the log-file writer (JSON or console) to writers,
// recording a deferred warning when the file cannot be used.
func appendFileWriter(writers []io.Writer, deferredWarnings []string, logFilePath string, format string) ([]io.Writer, []string) {
	if logFilePath == "" {
		return writers, append(deferredWarnings, "LOG_OUTPUT requires a file but LOG_FILE_PATH is not set; disabling file logging")
	}
	file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return writers, append(deferredWarnings, fmt.Sprintf("Failed to open log file '%s', disabling file logging: %v", logFilePath, err))
	}
	if format == "json" {
		return append(writers, file), deferredWarnings
	}
	return append(writers, newConsoleWriter(file)), deferredWarnings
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

// Init initializes the logger with the specified log level
func Init(level string) {
	InitWithOptions(Options{Level: level})
}

// InitWithOptions initializes the logger from the application settings.
// LOG_OUTPUT, LOG_FORMAT and LOG_FILE_PATH take precedence when set.
func InitWithOptions(options Options) {
	level := options.Level
	// Set time format
	zerolog.TimeFieldFormat = time.RFC3339Nano

	outputMode := strings.ToLower(settingOrEnv("LOG_OUTPUT", options.Output))
	if outputMode == "" {
		outputMode = "stdout"
	}

	format := strings.ToLower(settingOrEnv("LOG_FORMAT", options.Format))
	if format == "" {
		format = "console"
	}

	logFilePath := settingOrEnv("LOG_FILE_PATH", options.FilePath)

	stdoutEnabled := outputMode == "stdout" || outputMode == "both"
	fileEnabled := outputMode == "file" || outputMode == "both"

	writers := make([]io.Writer, 0, 2)
	deferredWarnings := make([]string, 0, 2)

	// Configure stdout writer
	if stdoutEnabled {
		writers = appendStdoutWriter(writers, format)
	}

	// Configure file writer if requested
	if fileEnabled {
		writers, deferredWarnings = appendFileWriter(writers, deferredWarnings, logFilePath, format)
	}

	// Fallback: if no writers configured, use stdout console
	if len(writers) == 0 {
		writers = append(writers, newConsoleWriter(os.Stdout))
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
	lvl, err := zerolog.ParseLevel(strings.ToLower(level))
	if err != nil {
		lvl = zerolog.InfoLevel
		log.Warn().Str("log_level_in", level).Msg("Invalid log level, defaulting to 'info'")
	}
	zerolog.SetGlobalLevel(lvl)

	// Log any deferred warnings about configuration
	for _, msg := range deferredWarnings {
		log.Warn().Msg(msg)
	}

	// Re-create logger with correct level after setting global level
	log.Logger = log.Output(output).Level(lvl)

	log.Info().
		Str("level", zerolog.GlobalLevel().String()).
		Str("output_mode", outputMode).
		Str("format", format).
		Bool("stdout_enabled", stdoutEnabled).
		Bool("file_enabled", fileEnabled).
		Str("log_file_path", logFilePath).
		Msg("Logger initialized")
}

// Get returns a pointer to the configured logger instance
func Get() *zerolog.Logger {
	return &log.Logger
}

// SetOutput changes the destination for log output.
// This is useful for redirecting logs to a file or a buffer during testing.
// Writes are serialized: vaults are listed, and logged, concurrently.
func SetOutput(w io.Writer) {
	log.Logger = log.Output(zerolog.SyncWriter(w))
}

// Event is an alias for zerolog.Event to allow building log entries without importing zerolog.
type Event = zerolog.Event

// HTTPEvent logs HTTP request events with standardized fields.
func HTTPEvent(method, path string, status int, durationMs float64) *zerolog.Event {
	return log.Info().
		Str("event_category", "http").
		Str("method", method).
		Str("path", path).
		Int("status", status).
		Float64("duration_ms", durationMs)
}

// HTTPError logs HTTP error events.
func HTTPError(method, path string, status int, err error) *zerolog.Event {
	return log.Error().
		Str("event_category", "http").
		Str("method", method).
		Str("path", path).
		Int("status", status).
		Err(err)
}

// PanicEvent logs panic recovery events.
func PanicEvent(err any, stack string) *zerolog.Event {
	return log.Error().
		Str("event_category", "panic").
		Interface("error", err).
		Str("stack", stack)
}
