package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	biometricpb "github.com/MAMUER/project/api/gen/biometric"
	"github.com/MAMUER/project/internal/middleware"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestBiometric_ProxyToBiometricWithUser_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	withProxy(g, "http://localhost:99999")
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/biometric/webhook", nil)
	g.proxyToBiometricWithUser(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestBiometric_ProxyToBiometricWithUser_Success(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"status":"ok"}`)); err != nil {
			t.Fatalf("write response: %v", err)
		}
	}))
	defer backend.Close()
	g := newTestGateway()
	withProxy(g, backend.URL)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/biometric/webhook", nil)
	g.proxyToBiometricWithUser(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestBiometric_ProxyToBiometricWithUser_WithWebhookSecret(t *testing.T) {
	var receivedSecret string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedSecret = r.Header.Get("X-Open-Wearables-Signature")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte(`{"status":"ok"}`)); err != nil {
			t.Fatalf("write response: %v", err)
		}
	}))
	defer backend.Close()
	g := newTestGateway()
	g.openWearablesWebhookSecret = "test-secret-123"
	withProxy(g, backend.URL)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/biometric/webhook", nil)
	g.proxyToBiometricWithUser(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "test-secret-123", receivedSecret)
}
func TestBiometric_AddBiometricRecordHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	withBiometricClient(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "POST", "/api/v1/biometric/records", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	g.addBiometricRecordHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestBiometric_AddBiometricRecordHandler_InvalidJSON(t *testing.T) {
	g := newTestGateway()
	withBiometricClient(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/biometric/records", bytes.NewReader([]byte(`{invalid`)))
	req.Header.Set("Content-Type", "application/json")
	g.addBiometricRecordHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestBiometric_AddBiometricRecordHandler_InvalidData(t *testing.T) {
	g := newTestGateway()
	withBiometricClient(g)
	w := httptest.NewRecorder()
	reqBody := []byte(`{"metric_type":"heart_rate","value":-10}`)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/biometric/records", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.addBiometricRecordHandler(w, req)
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
func TestBiometric_AddBiometricRecordHandler_Success(t *testing.T) {
	g := newTestGateway()
	withBiometricClient(g)
	w := httptest.NewRecorder()
	reqBody := []byte(`{"metric_type":"heart_rate","value":70,"timestamp":"2024-01-01T00:00:00Z","device_type":"watch"}`)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/biometric/records", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.addBiometricRecordHandler(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "status")
}
func TestBiometric_AddBiometricRecordHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	withBiometricClient(g)
	bioClient := g.biometricClient.(*mockBiometricClient)
	bioClient.addErr = grpcError(codes.Internal, "internal error")
	w := httptest.NewRecorder()
	reqBody := []byte(`{"metric_type":"heart_rate","value":70,"timestamp":"2024-01-01T00:00:00Z","device_type":"watch"}`)
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "POST", "/api/v1/biometric/records", bytes.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	g.addBiometricRecordHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestBiometric_GetBiometricRecordsHandler_MissingIdentityNotFound(t *testing.T) {
	g := newTestGateway()
	withBiometricClient(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.Background(), "GET", "/api/v1/biometric/records", nil)
	g.getBiometricRecordsHandler(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
func TestBiometric_GetBiometricRecordsHandler_Success(t *testing.T) {
	g := newTestGateway()
	withBiometricClient(g)
	bioClient := g.biometricClient.(*mockBiometricClient)
	bioClient.records["heart_rate"] = &biometricpb.BiometricRecord{
		Id:         "rec-1",
		UserId:     "user-123",
		MetricType: "heart_rate",
		Value:      70,
		DeviceType: "watch",
		Timestamp:  timestamppb.New(time.Now()),
		CreatedAt:  timestamppb.New(time.Now()),
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/biometric/records?metric_type=heart_rate", nil)
	g.getBiometricRecordsHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "records")
}
func TestBiometric_GetBiometricRecordsHandler_GRPCError(t *testing.T) {
	g := newTestGateway()
	withBiometricClient(g)
	bioClient := g.biometricClient.(*mockBiometricClient)
	bioClient.getErr = grpcError(codes.Internal, "internal error")
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/biometric/records", nil)
	g.getBiometricRecordsHandler(w, req)
	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
func TestBiometric_GetBiometricRecordsHandler_WithFilters(t *testing.T) {
	g := newTestGateway()
	withBiometricClient(g)
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "user-123"), "GET", "/api/v1/biometric/records?from=2026-01-01T00:00:00Z&to=2026-12-31T23:59:59Z&limit=50", nil)
	g.getBiometricRecordsHandler(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
func TestBiometric_AddBiometricRecordHandler_NoClient(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "u1"), "POST", "/api/v1/biometrics", bytes.NewReader([]byte(`{"metric_type":"hr","value":72}`)))
	req.Header.Set("Content-Type", "application/json")
	g.addBiometricRecordHandler(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestBiometric_AddBiometricRecordHandler_EncodeError(_ *testing.T) {
	g := newTestGateway()
	withBiometricClient(g)
	w := &failingHW{ResponseWriter: httptest.NewRecorder()}
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "u1"), "POST", "/api/v1/biometrics", bytes.NewReader([]byte(`{"metric_type":"hr","value":72}`)))
	req.Header.Set("Content-Type", "application/json")
	g.addBiometricRecordHandler(w, req)
}
func TestBiometric_GetBiometricRecordsHandler_NoClient(t *testing.T) {
	g := newTestGateway()
	w := httptest.NewRecorder()
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "u1"), "GET", "/api/v1/biometrics", nil)
	g.getBiometricRecordsHandler(w, req)
	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}
func TestBiometric_GetBiometricRecordsHandler_EncodeError(_ *testing.T) {
	g := newTestGateway()
	withBiometricClient(g)
	w := &failingHW{ResponseWriter: httptest.NewRecorder()}
	req := httptest.NewRequestWithContext(context.WithValue(context.Background(), middleware.UserIDKey, "u1"), "GET", "/api/v1/biometrics", nil)
	g.getBiometricRecordsHandler(w, req)
}
