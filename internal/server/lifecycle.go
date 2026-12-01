package server

import (
	"context"
	"github.com/MAMUER/project/internal/logger"
	"github.com/MAMUER/project/internal/sanitize"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"net/http"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

type Config struct {
	Port            string
	MetricsPort     string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

func DefaultConfig(port, metricsPort string) Config {
	return Config{
		Port:            port,
		MetricsPort:     metricsPort,
		ReadTimeout:     15 * time.Second,
		WriteTimeout:    30 * time.Second,
		IdleTimeout:     60 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}
}
func CreateMetricsServer(metricsPort string) *http.Server {
	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.Handler())
	return &http.Server{
		Addr:              ":" + metricsPort,
		Handler:           metricsMux,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
func Serve(log *logger.Logger, cfg Config, metricsMux, mainMux *http.ServeMux, mainHandler http.Handler) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	serveWithContext(ctx, log, cfg, metricsMux, mainHandler)
}
func ServeWithWork(log *logger.Logger, cfg Config, metricsMux, mainMux *http.ServeMux, mainHandler http.Handler, work func(ctx context.Context) error) {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	workDone := make(chan error, 1)
	go func() {
		workDone <- work(ctx)
	}()
	serveWithContext(ctx, log, cfg, metricsMux, mainHandler)
	select {
	case <-workDone:
	case <-time.After(cfg.ShutdownTimeout):
		log.Warn("Work did not finish in time")
	}
}
func serveWithContext(ctx context.Context, log *logger.Logger, cfg Config, metricsMux *http.ServeMux, mainHandler http.Handler) {
	metricsSrv := &http.Server{
		Addr:              ":" + cfg.MetricsPort,
		Handler:           metricsMux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mainHandler,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		log.Info("Starting metrics server", zap.String("port", sanitize.LogString(cfg.MetricsPort)))
		if err := metricsSrv.ListenAndServe(); err != nil && !strings.Contains(err.Error(), "Server closed") {
			log.Fatal("Metrics server failed", zap.Error(err))
		}
	}()
	go func() {
		log.Info("Starting service", zap.String("port", sanitize.LogString(cfg.Port)))
		if err := srv.ListenAndServe(); err != nil && !strings.Contains(err.Error(), "Server closed") {
			log.Fatal("Server failed", zap.Error(err))
		}
	}()
	<-ctx.Done()
	log.Info("Shutting down service")
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.ShutdownTimeout)
	defer cancel()
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Error("HTTP server shutdown error", zap.Error(err))
		}
	}()
	go func() {
		defer wg.Done()
		if err := metricsSrv.Shutdown(shutdownCtx); err != nil {
			log.Error("Metrics server shutdown error", zap.Error(err))
		}
	}()
	wg.Wait()
	log.Info("Service stopped")
}
