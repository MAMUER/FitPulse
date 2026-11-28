package main

import (
	"context"
	"net"
	"net/http"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
)

const (
	healthCheckTimeout = 2 * time.Second
	statusDown         = "down"
	statusUp           = "up"
)

func checkGRPCService(conn *grpc.ClientConn, serviceName string) string {
	if conn == nil {
		return statusDown
	}
	ctx, cancel := context.WithTimeout(context.Background(), healthCheckTimeout)
	defer cancel()

	healthClient := grpc_health_v1.NewHealthClient(conn)
	resp, err := healthClient.Check(ctx, &grpc_health_v1.HealthCheckRequest{Service: serviceName})
	if err != nil {
		return statusDown
	}
	if resp.GetStatus() == grpc_health_v1.HealthCheckResponse_SERVING {
		return statusUp
	}
	return statusDown
}

var closeHealthConn = func(conn net.Conn) error { return conn.Close() }

func checkTCPService(log *zap.Logger, addr string) string {
	if addr == "" {
		return statusDown
	}

	dialer := &net.Dialer{
		Timeout: healthCheckTimeout,
	}
	ctx := context.Background()
	conn, err := dialer.DialContext(ctx, "tcp", addr)
	if err != nil {
		return statusDown
	}
	defer func() {
		if closeErr := closeHealthConn(conn); closeErr != nil {
			log.Warn("Failed to close health probe connection", zap.Error(closeErr))
		}
	}()
	return statusUp
}

// @Summary      Gateway health check
// @Description  Returns health status of the gateway and its downstream services
// @Tags         Health
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /health [get]

func (g *gateway) healthHandler(w http.ResponseWriter, r *http.Request) {
	services := map[string]string{
		"user":      statusDown,
		"biometric": statusDown,
		"training":  statusDown,
	}

	if g.userConn != nil {
		services["user"] = checkGRPCService(g.userConn, "")
	} else if g.userClient != nil {
		services["user"] = statusUp
	}

	if g.biometricClient != nil {
		services["biometric"] = statusUp
	} else {
		services["biometric"] = checkTCPService(g.log.Logger, g.biometricAddr)
	}

	if g.trainingClient != nil {
		services["training"] = statusUp
	} else {
		services["training"] = checkTCPService(g.log.Logger, g.trainingAddr)
	}

	status := "ok"
	if services["user"] != statusUp {
		status = "degraded"
	}

	g.writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":     status,
		"service":    "gateway",
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
		"services":   services,
		"classifier": g.classifierURL,
	})
}
