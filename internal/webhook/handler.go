// Пакет webhook — приём веб-хуков OpenWearables.
package webhook

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/MAMUER/project/internal/config"
	"github.com/MAMUER/project/internal/metrics"
	"github.com/MAMUER/project/internal/middleware"
	"github.com/MAMUER/project/internal/sanitize"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

var logFatal = log.Fatal

const msgMethodNotAllowed = "method not allowed"

type Server struct {
	port                string
	db                  DB
	log                 *zap.Logger
	logFatal            func(v ...interface{})
	purgeTickerInterval time.Duration
	secret              []byte
	server              *http.Server
	shutdown            context.CancelFunc
	stopOnce            sync.Once
	done                chan struct{}
}

func NewServer(port string, db DB, log *zap.Logger) *Server {
	secret := []byte(config.GetEnv("OPEN_WEARABLES_WEBHOOK_SECRET"))
	if len(secret) == 0 {
		logFatal("OPEN_WEARABLES_WEBHOOK_SECRET is required")
	}
	ctx, cancel := context.WithCancel(context.Background())
	s := &Server{
		port:                port,
		db:                  db,
		log:                 log.Named("webhook"),
		logFatal:            func(v ...interface{}) { log.Sugar().Fatal(v...) },
		purgeTickerInterval: 5 * time.Minute,
		secret:              secret,
		shutdown:            cancel,
		done:                make(chan struct{}),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/integrations/open-wearables/webhook", s.handleWebhook)
	mux.HandleFunc("/api/v1/integrations/providers", s.handleListProviders)
	mux.HandleFunc("/api/v1/integrations/open-wearables/disconnect", s.handleDisconnect)
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("ok")); err != nil {
			s.log.Warn("Failed to write webhook health response", zap.Error(err))
		}
	})
	s.server = &http.Server{
		Addr:              ":" + port,
		Handler:           mux,
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		BaseContext: func(_ net.Listener) context.Context {
			return ctx
		},
	}
	return s
}
func (s *Server) Start() {
	if s.server == nil {
		s.log.Error("Webhook server is not initialized")
		return
	}
	go func() {
		s.log.Info("Open Wearables webhook server starting", zap.String("port", sanitize.LogString(s.port)))
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.logFatal("webhook server failed:", err)
		}
	}()
	go func() {
		s.purgeExpiredNonces()
	}()
}
func (s *Server) purgeExpiredNonces() {
	interval := s.purgeTickerInterval
	if interval <= 0 {
		interval = 5 * time.Minute
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			storage := NewStorage(s.db, s.log)
			purgeCtx, purgeCancel := context.WithTimeout(context.Background(), 30*time.Second)
			err := storage.PurgeExpiredNonces(purgeCtx)
			purgeCancel()
			if err != nil {
				s.log.Warn("failed to purge expired webhook nonces", zap.Error(err))
			}
		case <-s.done:
			return
		}
	}
}
func (s *Server) Stop(ctx context.Context) error {
	s.stopOnce.Do(func() { close(s.done) })
	if s.shutdown != nil {
		s.shutdown()
	}
	if s.server == nil {
		return nil
	}
	return s.server.Shutdown(ctx)
}
func (s *Server) handleListProviders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.log.Error("Method not allowed", zap.String("method", sanitize.LogString(r.Method)), zap.String("path", sanitize.LogString(r.URL.Path)))
		middleware.WriteErrorPage(w, http.StatusMethodNotAllowed)
		return
	}
	if !s.authenticateInternal(w, r) {
		return
	}
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		WriteResponse(w, http.StatusBadRequest, WebhookResponse{
			Status:  "error",
			Message: "user_id is required",
		})
		return
	}
	storage := NewStorage(s.db, s.log)
	sources, err := storage.GetSources(r.Context(), userID)
	if err != nil {
		s.log.Error("failed to get sources", zap.Error(err), zap.String("user_id", sanitize.LogString(userID)))
		WriteResponse(w, http.StatusInternalServerError, WebhookResponse{
			Status:  "error",
			Message: "failed to get sources",
		})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "ok",
		"providers": sources,
	}); err != nil {
		s.log.Warn("Failed to encode providers response", zap.Error(err))
	}
}
func (s *Server) handleDisconnect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.log.Error("Method not allowed", zap.String("method", sanitize.LogString(r.Method)), zap.String("path", sanitize.LogString(r.URL.Path)))
		middleware.WriteErrorPage(w, http.StatusMethodNotAllowed)
		return
	}
	if !s.authenticateInternal(w, r) {
		return
	}
	userID := r.URL.Query().Get("user_id")
	source := r.URL.Query().Get("source")
	if userID == "" || source == "" {
		WriteResponse(w, http.StatusBadRequest, WebhookResponse{
			Status:  "error",
			Message: "user_id and source are required",
		})
		return
	}
	storage := NewStorage(s.db, s.log)
	count, err := storage.DeleteBySource(r.Context(), userID, source)
	if err != nil {
		s.log.Error("failed to disconnect source", zap.Error(err),
			zap.String("user_id", sanitize.LogString(userID)),
			zap.String("source", sanitize.LogString(source)))
		WriteResponse(w, http.StatusInternalServerError, WebhookResponse{
			Status:  "error",
			Message: "failed to disconnect source",
		})
		return
	}
	WriteResponse(w, http.StatusOK, WebhookResponse{
		Status:  "success",
		Message: fmt.Sprintf("disconnected %s, removed %d records", source, count),
	})
}
func (s *Server) authenticateWebhook(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		WriteResponse(w, http.StatusMethodNotAllowed, WebhookResponse{
			Status:  "error",
			Message: msgMethodNotAllowed,
		})
		return false
	}
	if len(s.secret) > 0 {
		if err := ValidateSignature(s.secret, r); err != nil {
			s.log.Warn("invalid webhook signature", zap.Error(err))
			metrics.ErrorTotal.WithLabelValues("webhook", "invalid_signature").Inc()
			WriteResponse(w, http.StatusUnauthorized, WebhookResponse{
				Status:  "error",
				Message: "invalid signature",
			})
			return false
		}
	}
	return true
}

func (s *Server) authenticateInternal(w http.ResponseWriter, r *http.Request) bool {
	if len(s.secret) == 0 {
		WriteResponse(w, http.StatusServiceUnavailable, WebhookResponse{
			Status:  "error",
			Message: "authentication unavailable",
		})
		return false
	}
	provided := r.Header.Get("X-Open-Wearables-Signature")
	if subtle.ConstantTimeCompare([]byte(provided), s.secret) != 1 {
		s.log.Warn("invalid internal signature", zap.String("path", sanitize.LogString(r.URL.Path)))
		metrics.ErrorTotal.WithLabelValues("webhook", "invalid_internal_signature").Inc()
		WriteResponse(w, http.StatusUnauthorized, WebhookResponse{
			Status:  "error",
			Message: "invalid signature",
		})
		return false
	}
	return true
}
func (s *Server) decodeWebhookPayload(w http.ResponseWriter, r *http.Request) (*OpenWearablesWebhookPayload, bool) {
	body, err := readBody(r)
	if err != nil {
		s.log.Error("failed to read webhook body", zap.Error(err))
		WriteResponse(w, http.StatusBadRequest, WebhookResponse{
			Status:  "error",
			Message: "invalid request body",
		})
		return nil, false
	}
	payload, err := DecodePayload(body)
	if err != nil {
		s.log.Error("failed to decode payload", zap.Error(err))
		WriteResponse(w, http.StatusBadRequest, WebhookResponse{
			Status:  "error",
			Message: fmt.Sprintf("invalid payload: %v", err),
		})
		return nil, false
	}
	if time.Since(payload.Timestamp) > 5*time.Minute || time.Until(payload.Timestamp) > 5*time.Minute {
		s.log.Warn("webhook timestamp out of range", zap.Time("timestamp", payload.Timestamp))
		metrics.ErrorTotal.WithLabelValues("webhook", "timestamp_out_of_range").Inc()
		WriteResponse(w, http.StatusBadRequest, WebhookResponse{
			Status:  "error",
			Message: "timestamp out of range",
		})
		return nil, false
	}
	if payload.Nonce != "" {
		storage := NewStorage(s.db, s.log)
		if err := storage.CheckAndSaveNonce(r.Context(), payload.UserID, payload.Nonce, payload.Timestamp); err != nil {
			s.log.Warn("webhook nonce check failed", zap.Error(err), zap.String("user_id", sanitize.LogString(payload.UserID)))
			metrics.ErrorTotal.WithLabelValues("webhook", "nonce_reused").Inc()
			WriteResponse(w, http.StatusConflict, WebhookResponse{
				Status:  "error",
				Message: "duplicate webhook nonce",
			})
			return nil, false
		}
	}
	return payload, true
}
func (s *Server) saveWebhookMetrics(w http.ResponseWriter, r *http.Request, payload *OpenWearablesWebhookPayload) bool {
	if err := payload.Validate(); err != nil {
		s.log.Error("payload validation failed", zap.Error(err), zap.String("user_id", sanitize.LogString(payload.UserID)))
		WriteResponse(w, http.StatusBadRequest, WebhookResponse{
			Status:  "error",
			Message: fmt.Sprintf("validation failed: %v", err),
		})
		return false
	}
	storage := NewStorage(s.db, s.log)
	if err := storage.SaveMetrics(r.Context(), payload); err != nil {
		s.log.Error("failed to save metrics", zap.Error(err), zap.String("user_id", sanitize.LogString(payload.UserID)))
		metrics.ErrorTotal.WithLabelValues("webhook", "save_failed").Inc()
		WriteResponse(w, http.StatusInternalServerError, WebhookResponse{
			Status:  "error",
			Message: "failed to save metrics",
		})
		return false
	}
	return true
}
func (s *Server) handleWebhook(w http.ResponseWriter, r *http.Request) {
	if !s.authenticateWebhook(w, r) {
		return
	}
	payload, ok := s.decodeWebhookPayload(w, r)
	if !ok {
		return
	}
	if !s.saveWebhookMetrics(w, r, payload) {
		return
	}
	metrics.RequestsTotal.WithLabelValues("POST", "/api/v1/integrations/open-wearables/webhook", "200").Inc()
	WriteResponse(w, http.StatusOK, WebhookResponse{
		Status:  "success",
		Message: fmt.Sprintf("processed %d metrics", len(payload.Metrics)),
	})
}
func readBody(r *http.Request) (body []byte, err error) {
	limited := http.MaxBytesReader(nil, r.Body, 1<<20)
	defer func() {
		if closeErr := limited.Close(); closeErr != nil && err == nil {
			err = fmt.Errorf("close request body: %w", closeErr)
		}
	}()
	return io.ReadAll(limited)
}

