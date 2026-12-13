package webhook

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestServerStartWithNilServer(t *testing.T) {
	t.Run("nil server logs an error and returns", func(t *testing.T) {
		server := NewServer("8085", &mockDB{}, zap.NewNop())
		server.server = nil
		server.Start()
	})
}
func TestServerRoutesThroughMux(t *testing.T) {
	server := NewServer("8085", &mockDB{}, zap.NewNop())
	handler := server.server.Handler
	require.NotNil(t, handler)
	t.Run("health endpoint", func(t *testing.T) {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/health", nil))
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "ok", w.Body.String())
	})
	t.Run("metrics endpoint", func(t *testing.T) {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
		assert.Equal(t, http.StatusOK, w.Code)
	})
	t.Run("providers endpoint", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/integrations/providers?user_id=user-1", nil)
		req.Header.Set("X-Open-Wearables-Signature", string(server.secret))
		handler.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "providers")
	})
	t.Run("disconnect endpoint", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/integrations/open-wearables/disconnect?user_id=user-1&source=open_wearables", nil)
		req.Header.Set("X-Open-Wearables-Signature", string(server.secret))
		handler.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), "disconnected")
	})
	t.Run("webhook endpoint with wrong method", func(t *testing.T) {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/integrations/open-wearables/webhook", nil))
		assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
	})
	t.Run("unknown endpoint", func(t *testing.T) {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/unknown", nil))
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}
func TestReadBodyCloseError(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.Body = &fakeCloseErrorBodyForHandlerTest{}
	body, err := readBody(r)
	require.Error(t, err)
	assert.Empty(t, body)
	assert.Contains(t, err.Error(), "close request body")
}
func TestReadBodySuccess(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader([]byte(`{"ok":true}`)))
	body, err := readBody(r)
	require.NoError(t, err)
	assert.JSONEq(t, `{"ok":true}`, string(body))
}
func TestReadBodyTooLarge(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", io.NopCloser(&limitedReaderForHandlerTest{remaining: 2 << 20}))
	body, err := readBody(r)
	require.Error(t, err)
	assert.NotEmpty(t, body)
}

type limitedReaderForHandlerTest struct {
	remaining int
}

func (l *limitedReaderForHandlerTest) Read(p []byte) (int, error) {
	if l.remaining <= 0 {
		return 0, io.EOF
	}
	if len(p) > l.remaining {
		p = p[:l.remaining]
	}
	for i := range p {
		p[i] = 'a'
	}
	l.remaining -= len(p)
	return len(p), nil
}

type fakeCloseErrorBodyForHandlerTest struct{}

func (f *fakeCloseErrorBodyForHandlerTest) Read(p []byte) (int, error) {
	return 0, io.EOF
}
func (f *fakeCloseErrorBodyForHandlerTest) Close() error {
	return errors.New("close failed")
}
func TestServerHandleWebhookInvalidRequestBody(t *testing.T) {
	server := NewServer("8085", &mockDB{}, zap.NewNop())
	server.secret = nil
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/integrations/open-wearables/webhook", nil)
	r.Body = &errorReader{err: errors.New("read failed")}
	server.handleWebhook(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "invalid request body")
}
func TestServerHandleWebhookNonceBeginTxFailure(t *testing.T) {
	server := NewServer("8085", &mockDBWithNonceBeginError{}, zap.NewNop())
	w := httptest.NewRecorder()
	now := time.Now().UTC().Format(time.RFC3339)
	body := []byte(`{"user_id":"user-1","source":"open_wearables","timestamp":"` + now + `","nonce":"n1","metrics":[{"metric_type":"heart_rate","value":72.0}]}`)
	r := httptest.NewRequest(http.MethodPost, "/api/v1/integrations/open-wearables/webhook", bytes.NewReader(body))
	r.Header.Set("X-Open-Wearables-Signature", signTestBody(t, server.secret, body))
	server.handleWebhook(w, r)
	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Contains(t, w.Body.String(), "duplicate webhook nonce")
}
func TestServerStopIsIdempotent(t *testing.T) {
	t.Setenv("OPEN_WEARABLES_WEBHOOK_SECRET", "secret")
	server := NewServer("8085", &mockDB{}, zap.NewNop())
	require.NoError(t, server.Stop(context.Background()))
	require.NoError(t, server.Stop(context.Background()))
}

type fatalRecorder struct {
	called bool
}

func TestNewServerMissingSecretFatal(t *testing.T) {
	t.Setenv("OPEN_WEARABLES_WEBHOOK_SECRET", "")
	oldFatal := logFatal
	rec := &fatalRecorder{}
	logFatal = func(v ...interface{}) { rec.called = true }
	defer func() { logFatal = oldFatal }()
	_ = NewServer("8085", &mockDB{}, zap.NewNop())
	assert.True(t, rec.called)
}

type mockDBWithNonceBeginError struct{}

func (m *mockDBWithNonceBeginError) BeginTx(ctx context.Context, opts *sql.TxOptions) (Tx, error) {
	return nil, errors.New("database error")
}
func (m *mockDBWithNonceBeginError) ExecContext(ctx context.Context, query string, args ...interface{}) (Rower, error) {
	return &mockRower{}, nil
}
func (m *mockDBWithNonceBeginError) GetSources(ctx context.Context, userID string) ([]SourceInfo, error) {
	return nil, nil
}
func (m *mockDBWithNonceBeginError) DeleteBySource(ctx context.Context, userID, source string) (int64, error) {
	return 0, nil
}

type failingHealthWriter struct {
	http.ResponseWriter
}

func (f *failingHealthWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}
func TestServerHealthEndpointWriteError(t *testing.T) {
	mockDB := &mockDB{}
	log := zap.NewNop()
	server := NewServer("8085", mockDB, log)
	w := &failingHealthWriter{ResponseWriter: httptest.NewRecorder()}
	r := httptest.NewRequest(http.MethodGet, "/health", nil)
	server.server.Handler.ServeHTTP(w, r)
	assert.Equal(t, http.StatusOK, w.ResponseWriter.(*httptest.ResponseRecorder).Code)
}

type failingProvidersWriter struct {
	http.ResponseWriter
}

func (f *failingProvidersWriter) WriteHeader(int) {}
func (f *failingProvidersWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}
func TestServerHandleListProvidersWriteError(t *testing.T) {
	mockDB := &mockDB{}
	log := zap.NewNop()
	server := NewServer("8085", mockDB, log)
	w := &failingProvidersWriter{ResponseWriter: httptest.NewRecorder()}
	r := httptest.NewRequest(http.MethodGet, "/api/v1/integrations/providers?user_id=user-1", nil)
	r.Header.Set("X-Open-Wearables-Signature", string(server.secret))
	server.handleListProviders(w, r)
	rec := w.ResponseWriter.(*httptest.ResponseRecorder)
	assert.Equal(t, http.StatusOK, rec.Code)
}

type failingWriteResponseWriter struct {
	header http.Header
	code   int
}

func (f *failingWriteResponseWriter) Header() http.Header {
	if f.header == nil {
		f.header = make(http.Header)
	}
	return f.header
}
func (f *failingWriteResponseWriter) Write([]byte) (int, error)  { return 0, errors.New("write failed") }
func (f *failingWriteResponseWriter) WriteHeader(statusCode int) { f.code = statusCode }
func TestWriteResponseEncodeError(t *testing.T) {
	w := &failingWriteResponseWriter{}
	WriteResponse(w, http.StatusOK, WebhookResponse{Status: "ok", Message: "test"})
}

type mockDBWithPurgeError struct {
	mockDB
}

func (m *mockDBWithPurgeError) ExecContext(ctx context.Context, query string, args ...interface{}) (Rower, error) {
	return nil, errors.New("purge failed")
}
func TestServerStartListenAndServeError(t *testing.T) {
	t.Setenv("OPEN_WEARABLES_WEBHOOK_SECRET", "secret")
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer func() { _ = lis.Close() }()
	fatalCalled := make(chan struct{}, 1)
	server := NewServer(lis.Addr().String(), &mockDB{}, zap.NewNop())
	server.logFatal = func(v ...interface{}) {
		select {
		case fatalCalled <- struct{}{}:
		default:
		}
	}
	server.Start()
	select {
	case <-fatalCalled:
	case <-time.After(2 * time.Second):
		t.Fatal("logFatal was not called")
	}
	_ = server.Stop(context.Background())
}
func TestServerPurgeExpiredNoncesDefaultInterval(t *testing.T) {
	t.Setenv("OPEN_WEARABLES_WEBHOOK_SECRET", "secret")
	server := NewServer("8086", &mockDBWithPurgeError{}, zap.NewNop())
	server.purgeTickerInterval = 0
	go server.purgeExpiredNonces()
	time.Sleep(10 * time.Millisecond)
	_ = server.Stop(context.Background())
}
func TestServerPurgeExpiredNoncesError(t *testing.T) {
	t.Setenv("OPEN_WEARABLES_WEBHOOK_SECRET", "secret")
	server := NewServer("8085", &mockDBWithPurgeError{}, zap.NewNop())
	server.purgeTickerInterval = time.Millisecond
	go server.purgeExpiredNonces()
	time.Sleep(50 * time.Millisecond)
	_ = server.Stop(context.Background())
}

func TestHandleDisconnectAuthUnavailable(t *testing.T) {
	server := NewServer("8085", &mockDB{}, zap.NewNop())
	server.secret = nil

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/api/v1/integrations/open-wearables/disconnect?user_id=user-1&source=open_wearables", nil)
	server.handleDisconnect(w, r)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
	assert.Contains(t, w.Body.String(), "authentication unavailable")
}
