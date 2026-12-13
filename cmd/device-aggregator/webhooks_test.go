package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenWearablesWebhookHandler(t *testing.T) {
	t.Run("method not allowed", func(t *testing.T) {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/api/v1/integrations/open-wearables/webhook", nil)
		openWearablesWebhookHandler(w, r)
		assert.Equal(t, http.StatusMethodNotAllowed, w.Code)
	})
	t.Run("invalid json", func(t *testing.T) {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/api/v1/integrations/open-wearables/webhook", bytes.NewReader([]byte("not-json")))
		openWearablesWebhookHandler(w, r)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
	t.Run("valid webhook", func(t *testing.T) {
		w := httptest.NewRecorder()
		payload := map[string]interface{}{
			"user_id": "user-1",
			"source":  "open_wearables",
			"metrics": []map[string]interface{}{{"metric_type": "heart_rate", "value": 72.0}},
		}
		body, err := json.Marshal(payload)
		require.NoError(t, err)
		r := httptest.NewRequest(http.MethodPost, "/api/v1/integrations/open-wearables/webhook", bytes.NewReader(body))
		openWearablesWebhookHandler(w, r)
		assert.Equal(t, http.StatusOK, w.Code)
		var resp map[string]interface{}
		assert.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
		assert.Equal(t, "accepted", resp["status"])
		assert.Equal(t, false, resp["forwarded"])
	})
}
func TestHandleAggregatorWebhookSignature(t *testing.T) {
	payload := map[string]interface{}{
		"user_id": "user-1",
		"source":  "open_wearables",
		"metrics": []map[string]interface{}{{"metric_type": "heart_rate", "value": 72.0}},
	}
	body, err := json.Marshal(payload)
	require.NoError(t, err)
	t.Run("valid payload is accepted", func(t *testing.T) {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
		handleAggregatorWebhook(w, r, func(n map[string]interface{}) map[string]string {
			return map[string]string{"user_id": "user-1", "source": "open_wearables"}
		})
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

type failingBody struct{}

func (f *failingBody) Read([]byte) (int, error) {
	return 0, errors.New("read failed")
}
func (f *failingBody) Close() error {
	return nil
}
func TestHandleAggregatorWebhook_ReadBodyFailure(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodPost, "/", &failingBody{})
	handleAggregatorWebhook(w, r, func(n map[string]interface{}) map[string]string {
		return map[string]string{"user_id": "user-1", "source": "open_wearables"}
	})
	assert.Equal(t, http.StatusBadRequest, w.Code)
}

type failingWriter struct {
	http.ResponseWriter
}

func (f *failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}
func TestHandleAggregatorWebhook_WriteResponseError(t *testing.T) {
	payload := map[string]interface{}{
		"user_id": "user-1",
		"source":  "open_wearables",
	}
	body, err := json.Marshal(payload)
	require.NoError(t, err)
	w := &failingWriter{ResponseWriter: httptest.NewRecorder()}
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader(body))
	handleAggregatorWebhook(w, r, func(n map[string]interface{}) map[string]string {
		return map[string]string{"user_id": "user-1", "source": "open_wearables"}
	})
	rec := w.ResponseWriter.(*httptest.ResponseRecorder)
	assert.Equal(t, http.StatusOK, rec.Code)
}

type failingCloseBody struct {
	io.ReadCloser
}

func (f *failingCloseBody) Close() error {
	return errors.New("close failed")
}
func TestHandleAggregatorWebhook_CloseBodyError(t *testing.T) {
	w := httptest.NewRecorder()
	body := `{"user_id": "user-1", "source": "open_wearables"}`
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader([]byte(body)))
	r.Body = &failingCloseBody{ReadCloser: r.Body}
	handleAggregatorWebhook(w, r, func(n map[string]interface{}) map[string]string {
		return map[string]string{"user_id": "user-1", "source": "open_wearables"}
	})
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestForwardToBiometricService_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, biometricWebhookPath, r.URL.Path)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.NotEmpty(t, r.Header.Get("X-Webhook-Signature"))
		assert.NotEmpty(t, r.Header.Get("X-Webhook-Timestamp"))
		assert.NotEmpty(t, r.Header.Get("X-Webhook-Id"))
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()
	t.Setenv("BIOMETRIC_SERVICE_URL", srv.URL)
	t.Setenv("OPEN_WEARABLES_WEBHOOK_SECRET", "secret")

	status, err := forwardToBiometricService(context.Background(), []byte(`{"ok":true}`))
	require.NoError(t, err)
	assert.Equal(t, "202 Accepted", status)
}

func TestForwardToBiometricService_BadStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()
	t.Setenv("BIOMETRIC_SERVICE_URL", srv.URL)

	_, err := forwardToBiometricService(context.Background(), []byte(`{}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "status 502")
}

func TestForwardToBiometricService_BuildRequestError(t *testing.T) {
	t.Setenv("BIOMETRIC_SERVICE_URL", "http://bad\nhost")

	_, err := forwardToBiometricService(context.Background(), []byte(`{}`))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "create forward request")
}

func TestHandleAggregatorWebhook_ForwardSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()
	t.Setenv("BIOMETRIC_SERVICE_URL", srv.URL)

	w := httptest.NewRecorder()
	body := `{"user_id":"u1","source":"open_wearables"}`
	r := httptest.NewRequest(http.MethodPost, "/", bytes.NewReader([]byte(body)))
	handleAggregatorWebhook(w, r, func(n map[string]interface{}) map[string]string {
		return map[string]string{"user_id": "u1", "source": "open_wearables"}
	})

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]interface{}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, "accepted", resp["status"])
	assert.Equal(t, true, resp["forwarded"])
}
