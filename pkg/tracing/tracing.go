package tracing

import (
	"context"
	"fmt"
	"io"

	"github.com/gin-gonic/gin"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"github.com/uber/jaeger-client-go"
	"github.com/uber/jaeger-client-go/config"
	"github.com/uber/jaeger-client-go/log"
)

// Config holds tracing configuration
type Config struct {
	ServiceName    string  `mapstructure:"service_name"`
	JaegerEndpoint string  `mapstructure:"jaeger_endpoint"`
	SamplingRate   float64 `mapstructure:"sampling_rate"`
	Enabled        bool    `mapstructure:"enabled"`
}

// InitTracing initializes Jaeger tracing
func InitTracing(cfg *Config) (opentracing.Tracer, io.Closer, error) {
	if !cfg.Enabled {
		return opentracing.NoopTracer{}, &noopCloser{}, nil
	}

	// Jaeger configuration
	jaegerCfg := config.Configuration{
		ServiceName: cfg.ServiceName,
		Sampler: &config.SamplerConfig{
			Type:  jaeger.SamplerTypeConst,
			Param: cfg.SamplingRate,
		},
		Reporter: &config.ReporterConfig{
			LogSpans:           true,
			LocalAgentHostPort: cfg.JaegerEndpoint,
		},
	}

	// Initialize tracer
	tracer, closer, err := jaegerCfg.NewTracer(
		config.Logger(log.StdLogger),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to initialize tracer: %w", err)
	}

	// Set global tracer
	opentracing.SetGlobalTracer(tracer)

	return tracer, closer, nil
}

// TracingMiddleware returns a Gin middleware for distributed tracing
func TracingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extract span context from headers if present
		spanCtx, _ := opentracing.GlobalTracer().Extract(
			opentracing.HTTPHeaders,
			opentracing.HTTPHeadersCarrier(c.Request.Header),
		)

		// Start a new span
		span := opentracing.GlobalTracer().StartSpan(
			fmt.Sprintf("%s %s", c.Request.Method, c.FullPath()),
			ext.RPCServerOption(spanCtx),
		)
		defer span.Finish()

		// Set span tags
		ext.HTTPMethod.Set(span, c.Request.Method)
		ext.HTTPUrl.Set(span, c.Request.URL.String())
		ext.Component.Set(span, "gin-http")

		// Add span to context
		ctx := opentracing.ContextWithSpan(c.Request.Context(), span)
		c.Request = c.Request.WithContext(ctx)

		// Add trace ID to Gin context for logging
		if jaegerSpan, ok := span.Context().(jaeger.SpanContext); ok {
			c.Set("trace_id", jaegerSpan.TraceID().String())
			c.Set("span_id", jaegerSpan.SpanID().String())
		}

		// Process request
		c.Next()

		// Set response status
		ext.HTTPStatusCode.Set(span, uint16(c.Writer.Status()))
		if c.Writer.Status() >= 400 {
			ext.Error.Set(span, true)
		}
	}
}

// StartSpan starts a new span with the given operation name
func StartSpan(ctx context.Context, operationName string) (opentracing.Span, context.Context) {
	span, ctx := opentracing.StartSpanFromContext(ctx, operationName)
	return span, ctx
}

// StartSpanFromGinContext starts a new span from Gin context
func StartSpanFromGinContext(c *gin.Context, operationName string) opentracing.Span {
	span, _ := opentracing.StartSpanFromContext(c.Request.Context(), operationName)
	return span
}

// LogError logs an error to the span
func LogError(span opentracing.Span, err error) {
	if err != nil {
		ext.Error.Set(span, true)
		span.LogKV("error", err.Error())
	}
}

// SetTag sets a tag on the span
func SetTag(span opentracing.Span, key string, value interface{}) {
	span.SetTag(key, value)
}

// LogKV logs key-value pairs to the span
func LogKV(span opentracing.Span, keyValues ...interface{}) {
	span.LogKV(keyValues...)
}

// TraceDatabase wraps database operations with tracing
func TraceDatabase(ctx context.Context, operation, table string, fn func() error) error {
	span, _ := opentracing.StartSpanFromContext(ctx, fmt.Sprintf("db.%s", operation))
	defer span.Finish()

	// Set database tags
	span.SetTag("db.type", "postgresql")
	span.SetTag("db.operation", operation)
	span.SetTag("db.table", table)
	ext.Component.Set(span, "gorm")

	// Execute function
	err := fn()
	if err != nil {
		LogError(span, err)
	}

	return err
}

// TraceCache wraps cache operations with tracing
func TraceCache(ctx context.Context, operation, key string, fn func() error) error {
	span, _ := opentracing.StartSpanFromContext(ctx, fmt.Sprintf("cache.%s", operation))
	defer span.Finish()

	// Set cache tags
	span.SetTag("cache.type", "redis")
	span.SetTag("cache.operation", operation)
	span.SetTag("cache.key", key)
	ext.Component.Set(span, "redis")

	// Execute function
	err := fn()
	if err != nil {
		LogError(span, err)
	}

	return err
}

// TraceHTTPClient wraps HTTP client calls with tracing
func TraceHTTPClient(ctx context.Context, method, url string, fn func() error) error {
	span, _ := opentracing.StartSpanFromContext(ctx, fmt.Sprintf("http.%s", method))
	defer span.Finish()

	// Set HTTP client tags
	ext.HTTPMethod.Set(span, method)
	ext.HTTPUrl.Set(span, url)
	ext.SpanKindRPCClient.Set(span)
	ext.Component.Set(span, "http-client")

	// Execute function
	err := fn()
	if err != nil {
		LogError(span, err)
		ext.Error.Set(span, true)
	}

	return err
}

// GetTraceID extracts trace ID from context
func GetTraceID(ctx context.Context) string {
	span := opentracing.SpanFromContext(ctx)
	if span == nil {
		return ""
	}

	if jaegerSpan, ok := span.Context().(jaeger.SpanContext); ok {
		return jaegerSpan.TraceID().String()
	}

	return ""
}

// GetSpanID extracts span ID from context
func GetSpanID(ctx context.Context) string {
	span := opentracing.SpanFromContext(ctx)
	if span == nil {
		return ""
	}

	if jaegerSpan, ok := span.Context().(jaeger.SpanContext); ok {
		return jaegerSpan.SpanID().String()
	}

	return ""
}

// InjectSpanContext injects span context into HTTP headers
func InjectSpanContext(ctx context.Context, headers map[string]string) error {
	span := opentracing.SpanFromContext(ctx)
	if span == nil {
		return nil
	}

	carrier := opentracing.HTTPHeadersCarrier{}
	for k, v := range headers {
		carrier[k] = []string{v}
	}

	return opentracing.GlobalTracer().Inject(
		span.Context(),
		opentracing.HTTPHeaders,
		carrier,
	)
}

// noopCloser implements io.Closer for disabled tracing
type noopCloser struct{}

func (n *noopCloser) Close() error {
	return nil
}

// SpanFromGinContext extracts span from Gin context
func SpanFromGinContext(c *gin.Context) opentracing.Span {
	return opentracing.SpanFromContext(c.Request.Context())
}

// FinishSpan safely finishes a span
func FinishSpan(span opentracing.Span) {
	if span != nil {
		span.Finish()
	}
}

// TraceFunction wraps a function with tracing
func TraceFunction(ctx context.Context, operationName string, fn func(context.Context) error) error {
	span, ctx := StartSpan(ctx, operationName)
	defer span.Finish()

	err := fn(ctx)
	if err != nil {
		LogError(span, err)
	}

	return err
}

// TraceAsync wraps async operations with tracing
func TraceAsync(ctx context.Context, operationName string, fn func(context.Context)) {
	span, ctx := StartSpan(ctx, operationName)

	go func() {
		defer span.Finish()
		fn(ctx)
	}()
}
