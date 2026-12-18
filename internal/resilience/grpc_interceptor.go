package resilience

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/MAMUER/project/internal/sanitize"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CircuitBreakerLogger interface {
	Warn(msg string, fields ...zap.Field)
	Info(msg string, fields ...zap.Field)
}

func UnaryClientInterceptor(log CircuitBreakerLogger) grpc.UnaryClientInterceptor {
	breakers := &sync.Map{}
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		service := extractService(method)
		cb := loadCircuitBreaker(breakers, service)
		if !cb.allowRequest() {
			log.Warn("gRPC circuit breaker open",
				zap.String("service", sanitize.LogString(service)),
				zap.String("method", sanitize.LogString(method)),
			)
			return ErrCircuitOpen
		}
		err := invoker(ctx, method, req, reply, cc, opts...)
		if err != nil && isBusinessError(err) {
			// Business/validation errors indicate the service responded; do not trip breaker.
			cb.recordSuccess()
			return err
		}
		cb.recordResult(err)
		if err != nil && errors.Is(err, ErrCircuitOpen) {
			log.Warn("gRPC circuit breaker open",
				zap.String("service", sanitize.LogString(service)),
				zap.String("method", sanitize.LogString(method)),
			)
		}
		return err
	}
}

func isBusinessError(err error) bool {
	st, ok := status.FromError(err)
	if !ok {
		return false
	}
	switch st.Code() {
	case codes.InvalidArgument,
		codes.NotFound,
		codes.AlreadyExists,
		codes.PermissionDenied,
		codes.Unauthenticated,
		codes.FailedPrecondition,
		codes.Aborted,
		codes.OutOfRange,
		codes.Canceled:
		return true
	default:
		return false
	}
}

func extractService(method string) string {
	if method == "" {
		return "unknown"
	}
	parts := strings.Split(method, "/")
	if len(parts) >= 2 {
		return strings.TrimSpace(parts[1])
	}
	return strings.TrimSpace(method)
}
func loadCircuitBreaker(breakers *sync.Map, name string) *CircuitBreaker {
	if v, ok := breakers.Load(name); ok {
		return v.(*CircuitBreaker)
	}
	cb := NewCircuitBreaker(name, DefaultConfig())
	breakers.Store(name, cb)
	return cb
}
