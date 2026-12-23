package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/MAMUER/project/internal/logger"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/modules/rabbitmq"
	"github.com/testcontainers/testcontainers-go/wait"
)

func TestDataProcessorIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test")
	}
	if !isDockerAvailable(t) {
		t.Skip("Docker is not available")
	}
	ctx := context.Background()
	pgHost, pgPort := setupPostgres(ctx, t)
	_, _, rabbitURL := setupRabbitMQ(ctx, t)
	t.Setenv("DB_HOST", pgHost)
	t.Setenv("DB_PORT", pgPort)
	t.Setenv("POSTGRES_USER", "testuser")
	t.Setenv("POSTGRES_PASSWORD", "testpass")
	t.Setenv("POSTGRES_DB", "testdb")
	t.Setenv("DB_SSLMODE", "disable")
	t.Setenv("RABBITMQ_URL", rabbitURL)
	db, err := sql.Open("pgx", fmt.Sprintf("postgres://testuser:testpass@%s:%s/testdb?sslmode=disable", pgHost, pgPort))
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer func() { _ = db.Close() }()
	err = createTestTable(ctx, db)
	if err != nil {
		t.Fatalf("failed to create test table: %v", err)
	}
	defer func() {
		if _, dropErr := db.ExecContext(ctx, "DROP TABLE IF EXISTS biometric_data"); dropErr != nil {
			t.Logf("cleanup drop table: %v", dropErr)
		}
	}()
	processCtx, processCancel := context.WithCancel(ctx)
	log := logger.New("data-processor-test")
	go func() {
		if runErr := run(processCtx, log); runErr != nil {
			t.Logf("data processor run returned: %v", runErr)
		}
	}()
	amqpConn, err := amqp.Dial(rabbitURL)
	if err != nil {
		t.Fatalf("failed to connect to rabbitmq: %v", err)
	}
	defer func() { _ = amqpConn.Close() }()
	amqpCh, err := amqpConn.Channel()
	if err != nil {
		t.Fatalf("failed to open channel: %v", err)
	}
	defer func() { _ = amqpCh.Close() }()
	if _, err := amqpCh.QueueDeclare("biometric_events", true, false, false, false, nil); err != nil {
		t.Fatalf("failed to declare queue: %v", err)
	}
	userID := "integration-user-" + uuid.New().String()
	event := biometricEvent{
		UserID:     userID,
		MetricType: "heart_rate",
		Value:      160.0,
		Timestamp:  time.Now().UTC(),
		DeviceType: ptrString("test-device"),
	}
	body, err := json.Marshal(event)
	require.NoError(t, err)
	if err := amqpCh.Publish("", "biometric_events", false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
	}); err != nil {
		t.Fatalf("failed to publish event: %v", err)
	}
	assert.Eventually(t, func() bool {
		var count int
		err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM biometric_data WHERE user_id = $1", userID).Scan(&count)
		if err != nil {
			t.Logf("query error: %v", err)
			return false
		}
		return count == 1
	}, 15*time.Second, 500*time.Millisecond, "message should be processed and inserted")
	processCancel()
	time.Sleep(500 * time.Millisecond)
}
func setupPostgres(ctx context.Context, t *testing.T) (string, string) {
	t.Helper()
	pgContainer, err := postgres.Run(ctx, "postgres:19-alpine",
		testcontainers.WithEnv(map[string]string{
			"POSTGRES_USER":     "testuser",
			"POSTGRES_PASSWORD": "testpass",
			"POSTGRES_DB":       "testdb",
		}),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		t.Fatalf("failed to start postgres container: %v", err)
	}
	t.Cleanup(func() {
		if err := pgContainer.Terminate(ctx); err != nil {
			t.Logf("terminate postgres container: %v", err)
		}
	})
	pgHost, err := pgContainer.Host(ctx)
	if err != nil {
		t.Fatalf("failed to get postgres host: %v", err)
	}
	pgPort, err := pgContainer.MappedPort(ctx, "5432")
	if err != nil {
		t.Fatalf("failed to get postgres port: %v", err)
	}
	return pgHost, pgPort.Port()
}
func setupRabbitMQ(ctx context.Context, t *testing.T) (string, string, string) {
	t.Helper()
	rabbitContainer, err := rabbitmq.Run(ctx, "rabbitmq:4.4.1-management-alpine",
		testcontainers.WithEnv(map[string]string{
			"RABBITMQ_DEFAULT_USER": "testuser",
			"RABBITMQ_DEFAULT_PASS": "testpass",
		}),
		testcontainers.WithWaitStrategy(
			wait.ForLog("Server startup complete").WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		t.Fatalf("failed to start rabbitmq container: %v", err)
	}
	t.Cleanup(func() {
		if err := rabbitContainer.Terminate(ctx); err != nil {
			t.Logf("terminate rabbitmq container: %v", err)
		}
	})
	rabbitHost, err := rabbitContainer.Host(ctx)
	if err != nil {
		t.Fatalf("failed to get rabbitmq host: %v", err)
	}
	rabbitPort, err := rabbitContainer.MappedPort(ctx, "5672")
	if err != nil {
		t.Fatalf("failed to get rabbitmq port: %v", err)
	}
	rabbitURL := fmt.Sprintf("amqp://testuser:testpass@%s:%s/", rabbitHost, rabbitPort.Port())
	return rabbitHost, rabbitPort.Port(), rabbitURL
}
func createTestTable(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS biometric_data (
			id VARCHAR(36) PRIMARY KEY,
			user_id VARCHAR(255) NOT NULL,
			metric_type VARCHAR(100) NOT NULL,
			value DOUBLE PRECISION NOT NULL,
			timestamp TIMESTAMP NOT NULL,
			device_type VARCHAR(100),
			created_at TIMESTAMP NOT NULL
		)
	`)
	return err
}
func ptrString(s string) *string {
	return &s
}
func isDockerAvailable(t *testing.T) bool {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get("http://localhost:2375/version")
	if err != nil {
		return false
	}
	defer func() { _ = resp.Body.Close() }()
	return resp.StatusCode == http.StatusOK
}
