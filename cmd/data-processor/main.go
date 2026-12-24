package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/MAMUER/project/internal/config"
	"github.com/MAMUER/project/internal/db"
	"github.com/MAMUER/project/internal/domain/entity"
	"github.com/MAMUER/project/internal/domain/port"
	"github.com/MAMUER/project/internal/logger"
	"github.com/MAMUER/project/internal/metrics"
	"github.com/MAMUER/project/internal/queue"
	pgrepo "github.com/MAMUER/project/internal/repository/postgres"
	"github.com/MAMUER/project/internal/sanitize"
	"github.com/MAMUER/project/internal/server"
	"github.com/MAMUER/project/internal/telemetry"
	"github.com/MAMUER/project/internal/validator"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	amqp "github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

type biometricEvent struct {
	UserID     string    `json:"user_id"`
	MetricType string    `json:"metric_type"`
	Value      float64   `json:"value"`
	Timestamp  time.Time `json:"timestamp"`
	DeviceType *string   `json:"device_type,omitempty"`
	Source     string    `json:"source,omitempty"`
}

var allowedBiometricSources = map[string]struct{}{
	"apple_health": {},
	"garmin":       {},
	"health_connect": {},
	"open_wearables": {},
	"fitbit":         {},
	"withings":       {},
	"manual":         {},
	"unknown":        {},
}

func normalizeBiometricSource(source string) string {
	normalized := strings.ToLower(strings.TrimSpace(source))
	if _, ok := allowedBiometricSources[normalized]; ok {
		return normalized
	}
	return "unknown"
}

const (
	serviceName     = "data-processor"
	contentTypeJSON = "application/json"
	logFailedToNack = "Failed to nack message"
)

func main() {
	log := logger.New(serviceName)
	defer func() { _ = log.Sync() }()
	shutdownTraces := telemetry.InitTracer()
	defer func() {
		if err := shutdownTraces(context.Background()); err != nil {
			log.Warn("Failed to shutdown traces", zap.Error(err))
		}
	}()
	config.InitViper("data-processor")
	port := config.GetEnv("DATA_PROCESSOR_PORT", "8084")
	metricsPort := config.GetEnv("DATA_PROCESSOR_METRICS_PORT", "9092")
	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.Handler())
	healthMux := http.NewServeMux()
	healthMux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`{"status":"healthy"}`)); err != nil {
			log.Warn("Failed to write health response", zap.Error(err))
		}
	})
	cfg := server.DefaultConfig(port, metricsPort)
	server.ServeWithWork(log, cfg, metricsMux, healthMux, healthMux, func(ctx context.Context) error {
		return run(ctx, log)
	})
}
func run(ctx context.Context, log *logger.Logger) error {
	log.Info("Data processor service starting")
	dbCfg := db.Config{
		Host:     config.GetEnv("DB_HOST"),
		Port:     config.GetEnv("DB_PORT"),
		User:     config.GetEnv("POSTGRES_USER"),
		Password: config.GetEnv("POSTGRES_PASSWORD"),
		DBName:   config.GetEnv("POSTGRES_DB"),
		SSLMode:  config.GetEnv("DB_SSLMODE", "require"),
	}
	database, err := db.NewConnection(dbCfg)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer func() {
		if closeErr := database.Close(); closeErr != nil {
			log.Warn("Failed to close database connection", zap.Error(closeErr))
		}
	}()
	rabbitURL := config.GetEnv("RABBITMQ_URL", "")
	if rabbitURL == "" {
		return errors.New("RABBITMQ_URL is required")
	}
	queueName := config.GetEnv("BIOMETRIC_QUEUE_NAME", "biometric_events")
	consumer, err := queue.NewConsumer(rabbitURL, queueName, log)
	if err != nil {
		return fmt.Errorf("connect rabbitmq: %w", err)
	}
	defer func() {
		if closeErr := consumer.Close(); closeErr != nil {
			log.Warn("Failed to close queue consumer", zap.Error(closeErr))
		}
	}()
	stopDepthReporter := queue.StartDepthReporter(ctx, consumer.Channel(), queueName)
	defer stopDepthReporter()
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		bioRepo := pgrepo.NewBiometricRepository(database)
		consumeBiometricEvents(ctx, bioRepo, consumer, log)
	}()
	<-ctx.Done()
	log.Info("Waiting for in-flight messages to finish")
	done := make(chan struct{})
	go func() {
		defer close(done)
		wg.Wait()
	}()
	select {
	case <-done:
		log.Info("All messages processed")
	case <-time.After(30 * time.Second):
		log.Warn("Timeout waiting for messages, shutting down")
	}
	return nil
}
func processBiometricEvent(ctx context.Context, repo port.BiometricRepository, consumer queue.Consumer, log *logger.Logger, msg amqp.Delivery) {
	event, err := parseBiometricEvent(msg.Body)
	if err != nil {
		log.Error("Failed to parse biometric event", zap.Error(err), zap.String("body", sanitize.LogString(string(msg.Body))))
		metrics.ErrorTotal.WithLabelValues(serviceName, "parse_error").Inc()
		if nackErr := consumer.Nack(msg.DeliveryTag, false, false); nackErr != nil {
			log.Error(logFailedToNack, zap.Error(nackErr))
		}
		return
	}
	if err := validateBiometricEvent(event); err != nil {
		log.Error("Invalid biometric event", zap.Error(err), zap.String("user_id", sanitize.LogString(event.UserID)))
		metrics.ErrorTotal.WithLabelValues(serviceName, "validation_error").Inc()
		if nackErr := consumer.Nack(msg.DeliveryTag, false, false); nackErr != nil {
			log.Error(logFailedToNack, zap.Error(nackErr))
		}
		return
	}
	record := &entity.BiometricRecord{
		ID:         uuid.New().String(),
		UserID:     event.UserID,
		MetricType: event.MetricType,
		Value:      event.Value,
		Timestamp:  event.Timestamp,
		DeviceType: derefString(event.DeviceType),
		Source:     normalizeBiometricSource(event.Source),
	}
	if _, err := repo.Create(ctx, record); err != nil {
		log.Error("Failed to insert biometric record",
			zap.Error(err),
			zap.String("user_id", sanitize.LogString(event.UserID)),
			zap.String("metric_type", sanitize.LogString(event.MetricType)),
		)
		metrics.ErrorTotal.WithLabelValues(serviceName, "insert_error").Inc()
		if nackErr := consumer.Nack(msg.DeliveryTag, false, true); nackErr != nil {
			log.Error(logFailedToNack, zap.Error(nackErr))
		}
		return
	}
	if ackErr := consumer.Ack(msg.DeliveryTag, false); ackErr != nil {
		log.Error("Failed to ack message", zap.Error(ackErr))
	}
}
func consumeBiometricEvents(ctx context.Context, repo port.BiometricRepository, consumer queue.Consumer, log *logger.Logger) {
	msgs := consumer.Messages()
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-msgs:
			if !ok {
				log.Warn("RabbitMQ messages channel closed")
				return
			}
			processBiometricEvent(ctx, repo, consumer, log, msg)
		}
	}
}
func parseBiometricEvent(body []byte) (biometricEvent, error) {
	var event biometricEvent
	if err := json.Unmarshal(body, &event); err != nil {
		return event, fmt.Errorf("unmarshal event: %w", err)
	}
	if event.UserID == "" {
		return event, errors.New("user_id is empty")
	}
	if event.MetricType == "" {
		return event, errors.New("metric_type is empty")
	}
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}
	event.Source = normalizeBiometricSource(event.Source)
	return event, nil
}
func validateBiometricEvent(event biometricEvent) error {
	if event.UserID == "" {
		return errors.New("user_id is required")
	}
	if event.MetricType == "" {
		return errors.New("metric_type is required")
	}
	if event.Value < 0 {
		return errors.New("value cannot be negative")
	}
	rules, ok := validator.GetMetricRules(event.MetricType)
	if !ok {
		return fmt.Errorf("unknown metric_type: %s", event.MetricType)
	}
	if event.Value < rules.Min || event.Value > rules.Max {
		return fmt.Errorf("%s out of valid range (%g-%g)", rules.Name, rules.Min, rules.Max)
	}
	return nil
}
func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
