// Пакет telemetry — трассировка OpenTelemetry.
package telemetry

import (
	"context"
	"github.com/MAMUER/project/internal/sanitize"

	grpctrace "go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/MAMUER/project/internal/logger"
)

func ServerHandlerOption() grpc.ServerOption {
	return grpc.StatsHandler(grpctrace.NewServerHandler())
}

func ClientHandlerOption() grpc.DialOption {
	return grpc.WithStatsHandler(grpctrace.NewClientHandler())
}

func LogTraceFromContext(ctx context.Context, log *logger.Logger) {
	if span := trace.SpanFromContext(ctx); span.SpanContext().IsValid() {
		log.Info("gRPC tracing", zap.String("trace_id", sanitize.LogString(span.SpanContext().TraceID().String())))
	}
}

func GRPCMiddleware(log *logger.Logger) func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		if span := trace.SpanFromContext(ctx); span.SpanContext().IsValid() {
			traceID := span.SpanContext().TraceID().String()
			ctx = logger.WithTraceID(ctx, traceID)
		}
		return handler(ctx, req)
	}
}
