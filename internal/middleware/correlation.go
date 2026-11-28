package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

const (
	correlationIDUnknown = "unknown"
	correlationIDHeader  = "x-correlation-id"
)

func CorrelationIDHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cid := r.Header.Get("X-Correlation-ID")
		if cid == "" {
			cid = uuid.New().String()
		}
		ctx := context.WithValue(r.Context(), CorrelationIDKey, cid)
		w.Header().Set("X-Correlation-ID", cid)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func CorrelationIDGRPC() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		cid := ""
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			if vals := md.Get(correlationIDHeader); len(vals) > 0 {
				cid = vals[0]
			}
		}
		if cid == "" {
			cid = uuid.New().String()
		}

		ctx = context.WithValue(ctx, CorrelationIDKey, cid)
		ctx = metadata.AppendToOutgoingContext(ctx, correlationIDHeader, cid)

		return handler(ctx, req)
	}
}

func CorrelationIDGRPCClient() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		cid := GetCorrelationID(ctx)
		if cid != "" && cid != correlationIDUnknown {
			ctx = metadata.AppendToOutgoingContext(ctx, correlationIDHeader, cid)
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func GetCorrelationID(ctx context.Context) string {
	if ctx == nil {
		return correlationIDUnknown
	}
	if cid, ok := ctx.Value(CorrelationIDKey).(string); ok {
		return cid
	}
	return correlationIDUnknown
}

func GetUserID(ctx context.Context) string {
	if uid, ok := ctx.Value(UserIDKey).(string); ok {
		return uid
	}
	return "anonymous"
}
