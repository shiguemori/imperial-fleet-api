package logger

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// Logger interface for structured logging
type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	Fatal(msg string, fields ...Field)
	WithContext(ctx context.Context) Logger
	WithFields(fields ...Field) Logger
}

// Field represents a log field
type Field struct {
	Key   string
	Value interface{}
}

// AppLogger implements the Logger interface using logrus
type AppLogger struct {
	logger *logrus.Logger
	entry  *logrus.Entry
}

// Config holds logger configuration
type Config struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"` // json or text
	Output string `mapstructure:"output"` // stdout, stderr, or file path
}

// NewLogger creates a new structured logger
func NewLogger(config *Config) Logger {
	logger := logrus.New()

	// Set log level
	level, err := logrus.ParseLevel(config.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	// Set formatter
	if config.Format == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: time.RFC3339,
			FieldMap: logrus.FieldMap{
				logrus.FieldKeyTime:  "timestamp",
				logrus.FieldKeyLevel: "level",
				logrus.FieldKeyMsg:   "message",
				logrus.FieldKeyFunc:  "caller",
			},
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: time.RFC3339,
		})
	}

	// Set output
	switch config.Output {
	case "stderr":
		logger.SetOutput(os.Stderr)
	case "stdout":
		logger.SetOutput(os.Stdout)
	default:
		if config.Output != "" {
			file, err := os.OpenFile(config.Output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
			if err == nil {
				logger.SetOutput(file)
			} else {
				logger.SetOutput(os.Stdout)
				logger.Warnf("Failed to open log file %s, using stdout: %v", config.Output, err)
			}
		} else {
			logger.SetOutput(os.Stdout)
		}
	}

	return &AppLogger{
		logger: logger,
		entry:  logger.WithFields(logrus.Fields{}),
	}
}

// Debug logs a debug message
func (l *AppLogger) Debug(msg string, fields ...Field) {
	l.entry.WithFields(l.fieldsToLogrus(fields...)).Debug(msg)
}

// Info logs an info message
func (l *AppLogger) Info(msg string, fields ...Field) {
	l.entry.WithFields(l.fieldsToLogrus(fields...)).Info(msg)
}

// Warn logs a warning message
func (l *AppLogger) Warn(msg string, fields ...Field) {
	l.entry.WithFields(l.fieldsToLogrus(fields...)).Warn(msg)
}

// Error logs an error message
func (l *AppLogger) Error(msg string, fields ...Field) {
	l.entry.WithFields(l.fieldsToLogrus(fields...)).Error(msg)
}

// Fatal logs a fatal message and exits
func (l *AppLogger) Fatal(msg string, fields ...Field) {
	l.entry.WithFields(l.fieldsToLogrus(fields...)).Fatal(msg)
}

// WithContext adds context information to the logger
func (l *AppLogger) WithContext(ctx context.Context) Logger {
	entry := l.entry

	// Extract trace ID from context if available
	if traceID := ctx.Value("trace_id"); traceID != nil {
		entry = entry.WithField("trace_id", traceID)
	}

	// Extract request ID from context if available
	if requestID := ctx.Value("request_id"); requestID != nil {
		entry = entry.WithField("request_id", requestID)
	}

	// Extract user ID from context if available
	if userID := ctx.Value("user_id"); userID != nil {
		entry = entry.WithField("user_id", userID)
	}

	return &AppLogger{
		logger: l.logger,
		entry:  entry,
	}
}

// WithFields adds fields to the logger
func (l *AppLogger) WithFields(fields ...Field) Logger {
	return &AppLogger{
		logger: l.logger,
		entry:  l.entry.WithFields(l.fieldsToLogrus(fields...)),
	}
}

// fieldsToLogrus converts Field slice to logrus.Fields
func (l *AppLogger) fieldsToLogrus(fields ...Field) logrus.Fields {
	logrusFields := make(logrus.Fields)
	for _, field := range fields {
		logrusFields[field.Key] = field.Value
	}
	return logrusFields
}

// Helper functions for creating fields
func String(key, value string) Field {
	return Field{Key: key, Value: value}
}

func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}

func Int64(key string, value int64) Field {
	return Field{Key: key, Value: value}
}

func Uint(key string, value uint) Field {
	return Field{Key: key, Value: value}
}

func Float64(key string, value float64) Field {
	return Field{Key: key, Value: value}
}

func Bool(key string, value bool) Field {
	return Field{Key: key, Value: value}
}

func Error(err error) Field {
	return Field{Key: "error", Value: err.Error()}
}

func Duration(key string, value time.Duration) Field {
	return Field{Key: key, Value: value.String()}
}

func Any(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// GinLogger returns a gin middleware for logging HTTP requests
func GinLogger(logger Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// Process request
		c.Next()

		// Calculate latency
		latency := time.Since(start)

		// Get client IP
		clientIP := c.ClientIP()

		// Get status code
		statusCode := c.Writer.Status()

		// Get request size
		bodySize := c.Writer.Size()

		// Build log message
		if raw != "" {
			path = path + "?" + raw
		}

		// Determine log level based on status code
		logLevel := "info"
		if statusCode >= 400 && statusCode < 500 {
			logLevel = "warn"
		} else if statusCode >= 500 {
			logLevel = "error"
		}

		fields := []Field{
			String("method", c.Request.Method),
			String("path", path),
			String("client_ip", clientIP),
			Int("status_code", statusCode),
			Int("body_size", bodySize),
			Duration("latency", latency),
			String("user_agent", c.Request.UserAgent()),
		}

		// Add request ID if available
		if requestID := c.GetString("request_id"); requestID != "" {
			fields = append(fields, String("request_id", requestID))
		}

		// Add user ID if available
		if userID := c.GetString("user_id"); userID != "" {
			fields = append(fields, String("user_id", userID))
		}

		message := fmt.Sprintf("%s %s", c.Request.Method, path)

		switch logLevel {
		case "warn":
			logger.Warn(message, fields...)
		case "error":
			logger.Error(message, fields...)
		default:
			logger.Info(message, fields...)
		}
	}
}

// AuditLogger logs audit events
type AuditLogger struct {
	logger Logger
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(logger Logger) *AuditLogger {
	return &AuditLogger{logger: logger}
}

// LogUserAction logs user actions for audit purposes
func (a *AuditLogger) LogUserAction(ctx context.Context, action, resource string, userID uint, details map[string]interface{}) {
	fields := []Field{
		String("event_type", "user_action"),
		String("action", action),
		String("resource", resource),
		Uint("user_id", userID),
		Any("details", details),
	}

	a.logger.WithContext(ctx).Info("User action performed", fields...)
}

// LogSystemEvent logs system events
func (a *AuditLogger) LogSystemEvent(ctx context.Context, event string, details map[string]interface{}) {
	fields := []Field{
		String("event_type", "system_event"),
		String("event", event),
		Any("details", details),
	}

	a.logger.WithContext(ctx).Info("System event occurred", fields...)
}

// LogSecurityEvent logs security-related events
func (a *AuditLogger) LogSecurityEvent(ctx context.Context, event string, severity string, details map[string]interface{}) {
	fields := []Field{
		String("event_type", "security_event"),
		String("event", event),
		String("severity", severity),
		Any("details", details),
	}

	switch severity {
	case "high", "critical":
		a.logger.WithContext(ctx).Error("Security event detected", fields...)
	case "medium":
		a.logger.WithContext(ctx).Warn("Security event detected", fields...)
	default:
		a.logger.WithContext(ctx).Info("Security event detected", fields...)
	}
}
