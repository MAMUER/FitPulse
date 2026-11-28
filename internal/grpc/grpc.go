// Пакет grpc — утилиты gRPC-сервера и клиента.
package grpc

import (
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"

	"github.com/MAMUER/project/internal/config"
)

type Config struct {
	CertFile string
	KeyFile  string
	CAFile   string
}

func (c Config) Validate() error {
	if c.CertFile == "" && c.KeyFile == "" {
		return nil
	}
	if c.CertFile == "" {
		return errors.New("GRPC_TLS_CERT_FILE is required when TLS is enabled")
	}
	if c.KeyFile == "" {
		return errors.New("GRPC_TLS_KEY_FILE is required when TLS is enabled")
	}
	return nil
}

func LoadConfig() Config {
	return Config{
		CertFile: config.GetEnv("GRPC_TLS_CERT_FILE"),
		KeyFile:  config.GetEnv("GRPC_TLS_KEY_FILE"),
		CAFile:   config.GetEnv("GRPC_TLS_CA_FILE"),
	}
}

func NewServer(opts ...grpc.ServerOption) *grpc.Server {
	s, _ := NewServerWithHealth(opts...)
	return s
}

func NewServerWithHealth(opts ...grpc.ServerOption) (*grpc.Server, *health.Server) {
	creds, err := GetServerTLSCredentials()
	var serverOpts []grpc.ServerOption
	if err == nil && creds != nil {
		serverOpts = append(serverOpts, grpc.Creds(creds))
	}
	serverOpts = append(serverOpts, opts...)
	s := grpc.NewServer(serverOpts...)
	h := health.NewServer()
	h.SetServingStatus("", grpc_health_v1.HealthCheckResponse_SERVING)
	grpc_health_v1.RegisterHealthServer(s, h)
	return s, h
}

func NewClient(target string, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
	creds, err := GetClientTLSCredentials()
	var dialOpts []grpc.DialOption
	if err != nil {
		return nil, err
	}
	if creds != nil {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(creds))
	} else {
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}
	dialOpts = append(dialOpts, opts...)
	return grpc.NewClient(target, dialOpts...)
}
