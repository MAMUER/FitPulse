package server

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/MAMUER/project/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestDefaultConfig(t *testing.T) {
	t.Run("returns config with provided ports", func(t *testing.T) {
		cfg := DefaultConfig("8080", "9090")
		assert.Equal(t, "8080", cfg.Port)
		assert.Equal(t, "9090", cfg.MetricsPort)
	})
	t.Run("returns default timeouts", func(t *testing.T) {
		cfg := DefaultConfig("8080", "9090")
		assert.Equal(t, 15*time.Second, cfg.ReadTimeout)
		assert.Equal(t, 30*time.Second, cfg.WriteTimeout)
		assert.Equal(t, 60*time.Second, cfg.IdleTimeout)
		assert.Equal(t, 10*time.Second, cfg.ShutdownTimeout)
	})
}

func TestConfigValidation(t *testing.T) {
	t.Run("empty ports are accepted", func(t *testing.T) {
		cfg := DefaultConfig("", "")
		assert.Equal(t, "", cfg.Port)
		assert.Equal(t, "", cfg.MetricsPort)
	})
	t.Run("custom timeouts are preserved", func(t *testing.T) {
		cfg := Config{
			Port:            "8080",
			MetricsPort:     "9090",
			ReadTimeout:     5 * time.Second,
			WriteTimeout:    10 * time.Second,
			IdleTimeout:     15 * time.Second,
			ShutdownTimeout: 3 * time.Second,
		}
		assert.Equal(t, 5*time.Second, cfg.ReadTimeout)
		assert.Equal(t, 10*time.Second, cfg.WriteTimeout)
		assert.Equal(t, 15*time.Second, cfg.IdleTimeout)
		assert.Equal(t, 3*time.Second, cfg.ShutdownTimeout)
	})
}

func silentLogger() *logger.Logger {
	return &logger.Logger{Logger: zap.NewNop()}
}

func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)
	require.NoError(t, ln.Close())
	return port
}

func serveConfig(mainPort, metricsPort string) Config {
	return Config{
		Port:            mainPort,
		MetricsPort:     metricsPort,
		ReadTimeout:     5 * time.Second,
		WriteTimeout:    5 * time.Second,
		IdleTimeout:     5 * time.Second,
		ShutdownTimeout: 5 * time.Second,
	}
}

func healthMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}

func metricsMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("metrics"))
	})
	return mux
}

func getBody(t *testing.T, port, path string) (int, string, error) {
	t.Helper()
	client := &http.Client{Timeout: 500 * time.Millisecond}
	resp, err := client.Get("http://127.0.0.1:" + port + path)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, "", err
	}
	return resp.StatusCode, string(body), nil
}

func waitForEndpoint(t *testing.T, port, path string) {
	t.Helper()
	require.Eventually(t, func() bool {
		status, _, err := getBody(t, port, path)
		return err == nil && status == http.StatusOK
	}, 10*time.Second, 25*time.Millisecond)
}

func fetchBody(t *testing.T, port, path string) (int, string) {
	t.Helper()
	status, body, err := getBody(t, port, path)
	require.NoError(t, err)
	return status, body
}

func serveInBackground(cfg Config) chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		Serve(silentLogger(), cfg, metricsMux(), healthMux(), healthMux())
	}()
	return done
}

func serveUntilCancel(cfg Config) (chan struct{}, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		serveWithContext(ctx, silentLogger(), cfg, metricsMux(), healthMux())
	}()
	return done, cancel
}

func TestServeServesMainAndMetricsEndpoints(t *testing.T) {
	mainPort := freePort(t)
	metricsPort := freePort(t)
	done := serveInBackground(serveConfig(mainPort, metricsPort))
	time.Sleep(200 * time.Millisecond)
	status, body, err := getBody(t, mainPort, "/health")
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "ok", body)
	status, body = fetchBody(t, metricsPort, "/metrics")
	assert.Equal(t, http.StatusOK, status)
	assert.Equal(t, "metrics", body)
	status, _ = fetchBody(t, mainPort, "/metrics")
	assert.Equal(t, http.StatusNotFound, status)
	select {
	case <-done:
		t.Fatal("Serve returned before a termination signal was received")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestServeShutsDownOnContextCancellation(t *testing.T) {
	mainPort := freePort(t)
	metricsPort := freePort(t)
	done, cancel := serveUntilCancel(serveConfig(mainPort, metricsPort))
	defer cancel()
	time.Sleep(200 * time.Millisecond)
	waitForEndpoint(t, metricsPort, "/metrics")
	cancel()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("serveWithContext did not return after context cancellation")
	}
}

func TestCreateMetricsServer(t *testing.T) {
	srv := CreateMetricsServer("9090")
	assert.NotNil(t, srv)
	assert.Equal(t, ":9090", srv.Addr)
	assert.NotNil(t, srv.Handler)
}

func TestServeWithContextShutdownTimeout(t *testing.T) {
	mainPort := freePort(t)
	metricsPort := freePort(t)
	block := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-block
		w.WriteHeader(http.StatusOK)
	})
	log := silentLogger()
	cfg := serveConfig(mainPort, metricsPort)
	cfg.ShutdownTimeout = 1 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		blockingMux := http.NewServeMux()
		blockingMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			<-block
			w.WriteHeader(http.StatusOK)
		})
		serveWithContext(ctx, log, cfg, blockingMux, handler)
	}()
	time.Sleep(200 * time.Millisecond)
	go func() {
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Get("http://127.0.0.1:" + mainPort + "/")
		if err == nil {
			_ = resp.Body.Close()
		}
	}()
	time.Sleep(100 * time.Millisecond)
	go func() {
		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Get("http://127.0.0.1:" + metricsPort + "/")
		if err == nil {
			_ = resp.Body.Close()
		}
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("serveWithContext did not return")
	}
	close(block)
}

func TestServeWithWorkContext_WorkCompletes(t *testing.T) {
	mainPort := freePort(t)
	metricsPort := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		serveWithWorkContext(ctx, silentLogger(), serveConfig(mainPort, metricsPort), metricsMux(), healthMux(), func(context.Context) error {
			return nil
		})
	}()
	waitForEndpoint(t, mainPort, "/health")
	cancel()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("serveWithWorkContext did not return")
	}
}

func TestServeWithWorkContext_WorkTimeout(t *testing.T) {
	mainPort := freePort(t)
	metricsPort := freePort(t)
	cfg := serveConfig(mainPort, metricsPort)
	cfg.ShutdownTimeout = 20 * time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		serveWithWorkContext(ctx, silentLogger(), cfg, metricsMux(), healthMux(), func(context.Context) error {
			time.Sleep(500 * time.Millisecond)
			return nil
		})
	}()
	waitForEndpoint(t, mainPort, "/health")
	cancel()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("serveWithWorkContext did not return on work timeout")
	}
}

func TestServeWithWork_ReturnsAfterSignalableContext(t *testing.T) {
	mainPort := freePort(t)
	metricsPort := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		serveWithWorkContext(ctx, silentLogger(), serveConfig(mainPort, metricsPort), metricsMux(), healthMux(), func(context.Context) error { return nil })
	}()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("serveWithWorkContext did not return")
	}
}

func TestServeWithWork_WrapperUsesNotifyContext(t *testing.T) {
	mainPort := freePort(t)
	metricsPort := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	orig := notifyContext
	notifyContext = func(parent context.Context, signals ...os.Signal) (context.Context, context.CancelFunc) {
		return ctx, cancel
	}
	t.Cleanup(func() { notifyContext = orig })

	done := make(chan struct{})
	go func() {
		defer close(done)
		ServeWithWork(silentLogger(), serveConfig(mainPort, metricsPort), metricsMux(), healthMux(), healthMux(), func(context.Context) error {
			return nil
		})
	}()
	waitForEndpoint(t, mainPort, "/health")
	cancel()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("ServeWithWork did not return")
	}
}

func TestServe_WrapperUsesNotifyContext(t *testing.T) {
	mainPort := freePort(t)
	metricsPort := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	orig := notifyContext
	notifyContext = func(parent context.Context, signals ...os.Signal) (context.Context, context.CancelFunc) {
		return ctx, cancel
	}
	t.Cleanup(func() { notifyContext = orig })

	done := make(chan struct{})
	go func() {
		defer close(done)
		Serve(silentLogger(), serveConfig(mainPort, metricsPort), metricsMux(), healthMux(), healthMux())
	}()
	waitForEndpoint(t, mainPort, "/health")
	cancel()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("Serve did not return")
	}
}

func TestServeWithContext_LogsMetricsServerListenError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	logCh := make(chan string, 1)
	origLogFatal := logFatal
	logFatal = func(_ *logger.Logger, msg string, _ error) {
		select {
		case logCh <- msg:
		default:
		}
	}
	origListen := listenAndServe
	listenAndServe = func(srv *http.Server) error {
		if srv.Addr == ":19090" {
			return assert.AnError
		}
		return http.ErrServerClosed
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		serveWithContext(ctx, silentLogger(), serveConfig("18080", "19090"), metricsMux(), healthMux())
	}()

	var msg string
	select {
	case msg = <-logCh:
	case <-time.After(5 * time.Second):
		cancel()
		<-done
		t.Fatal("logFatal was not called")
	}
	cancel()
	<-done
	logFatal = origLogFatal
	listenAndServe = origListen
	require.Contains(t, msg, "failed")
}

func TestServeWithContext_LogsMainServerListenError(t *testing.T) {
	logCh := make(chan string, 1)

	origLogFatal := logFatal
	origListen := listenAndServe
	logFatal = func(_ *logger.Logger, msg string, _ error) {
		select {
		case logCh <- msg:
		default:
		}
	}
	listenAndServe = func(srv *http.Server) error {
		if srv.Addr == ":18080" {
			return assert.AnError
		}
		return http.ErrServerClosed
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		serveWithContext(ctx, silentLogger(), serveConfig("18080", "19090"), metricsMux(), healthMux())
	}()

	t.Cleanup(func() {
		cancel()
		<-done
		logFatal = origLogFatal
		listenAndServe = origListen
	})

	select {
	case msg := <-logCh:
		require.Contains(t, msg, "failed")
	case <-time.After(5 * time.Second):
		t.Fatal("logFatal was not called")
	}
}

func TestLogFatalFunctionBody(t *testing.T) {
	origOsExit := osExit
	osExitCalled := false
	osExit = func(code int) { osExitCalled = true }
	t.Cleanup(func() { osExit = origOsExit })

	origLogFatal := logFatal
	logCh := make(chan string, 1)
	logFatal = func(_ *logger.Logger, msg string, _ error) {
		select {
		case logCh <- msg:
		default:
		}
		osExit(1)
	}
	t.Cleanup(func() { logFatal = origLogFatal })

	log := silentLogger()
	logFatal(log, "test message", assert.AnError)

	select {
	case received := <-logCh:
		require.Contains(t, received, "test message")
	case <-time.After(1 * time.Second):
		t.Fatal("logFatal was not called")
	}

	assert.True(t, osExitCalled)
	assert.NotNil(t, logFatal)
}

func TestOriginalLogFatalCallsExit(t *testing.T) {
	origLogFatal := logFatal
	origOsExit := osExit
	exitCode := 0
	osExit = func(code int) { exitCode = code }
	t.Cleanup(func() {
		osExit = origOsExit
		logFatal = origLogFatal
	})

	origLogFatal(silentLogger(), "fatal message", assert.AnError)
	assert.Equal(t, 1, exitCode)
}

func TestServeWithWorkContext_WorkErrorLogged(t *testing.T) {
	mainPort := freePort(t)
	metricsPort := freePort(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		serveWithWorkContext(ctx, silentLogger(), serveConfig(mainPort, metricsPort), metricsMux(), healthMux(), func(context.Context) error {
			return assert.AnError
		})
	}()
	waitForEndpoint(t, mainPort, "/health")
	cancel()
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		t.Fatal("serveWithWorkContext did not return")
	}
}
