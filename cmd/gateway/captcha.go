package main

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"go.uber.org/zap"
)

type CaptchaProvider interface {
	Verify(responseToken, clientIP string) (bool, error)
	Name() string
}

func postCaptcha(logPrefix, url, secret, token, clientIP string) ([]byte, error) {
	resp, err := http.Post(url, // #nosec G107 -- url задаётся конфигом (Turnstile verify)
		"application/x-www-form-urlencoded",
		strings.NewReader(fmt.Sprintf("secret=%s&response=%s&remoteip=%s",
			secret, token, clientIP)))
	if err != nil {
		return nil, fmt.Errorf("%s verify request: %w", logPrefix, err)
	}
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil {
			zap.L().Warn("Failed to close captcha response body", zap.Error(closeErr))
		}
	}()
	body, readErr := io.ReadAll(resp.Body)
	if readErr != nil {
		return nil, fmt.Errorf("%s response read: %w", logPrefix, readErr)
	}
	return body, nil
}

type turnstileConfig struct {
	secretKey string
	timeout   time.Duration
}

func newTurnstileProvider(secretKey string) CaptchaProvider {
	return &turnstileConfig{
		secretKey: secretKey,
		timeout:   10 * time.Second,
	}
}
func (c *turnstileConfig) Name() string {
	return "cloudflare-turnstile"
}
func (c *turnstileConfig) Verify(responseToken, clientIP string) (bool, error) {
	if responseToken == "" {
		return false, nil
	}
	resp, err := postCaptcha("turnstile", "https://challenges.cloudflare.com/turnstile/v0/siteverify",
		c.secretKey, responseToken, clientIP)
	if err != nil {
		return false, err
	}
	var result struct {
		Success     bool     `json:"success"`
		ChallengeTS string   `json:"challenge_ts"`
		Hostname    string   `json:"hostname"`
		ErrorCodes  []string `json:"error-codes"`
		Action      string   `json:"action"`
		Cdata       string   `json:"cdata"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return false, fmt.Errorf("turnstile response parse: %w", err)
	}
	if !result.Success {
		return false, fmt.Errorf("turnstile failed: %v", result.ErrorCodes)
	}
	return true, nil
}

type captchaMiddleware struct {
	provider CaptchaProvider
	log      *zap.Logger
}
type captchaResponse struct {
	Error           string `json:"error"`
	CaptchaRequired bool   `json:"captcha_required"`
	SiteKey         string `json:"site_key,omitempty"`
}

func (m *captchaMiddleware) WriteCaptchaRequired(w http.ResponseWriter, siteKey string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusTooManyRequests)
	if err := json.NewEncoder(w).Encode(captchaResponse{
		Error:           "Rate limit exceeded. Please complete CAPTCHA.",
		CaptchaRequired: true,
		SiteKey:         siteKey,
	}); err != nil && m.log != nil {
		m.log.Error("Failed to encode captcha challenge response", zap.Error(err))
	}
}
func (m *captchaMiddleware) VerifyCaptchaToken(r *http.Request, clientIP string) (bool, error) {
	token := r.Header.Get("X-Captcha-Token")
	if token == "" {
		return false, nil
	}
	valid, err := m.provider.Verify(token, clientIP)
	if err != nil {
		m.log.Warn("CAPTCHA verification failed", zap.Error(err))
	}
	return valid, err
}
func loadCaptchaProvider() (CaptchaProvider, string, error) {
	provider := os.Getenv("CAPTCHA_PROVIDER")
	switch provider {
	case "cloudflare", "":
		secretKey := os.Getenv("CLOUDFLARE_TURNSTILE_SECRET_KEY")
		if secretKey == "" {
			return nil, "", errors.New("CLOUDFLARE_TURNSTILE_SECRET_KEY is required for cloudflare provider")
		}
		siteKey := os.Getenv("CLOUDFLARE_TURNSTILE_SITE_KEY")
		if siteKey == "" {
			return nil, "", errors.New("CLOUDFLARE_TURNSTILE_SITE_KEY is required for cloudflare provider")
		}
		return newTurnstileProvider(secretKey), siteKey, nil
	case "hcaptcha":
		secretKey := os.Getenv("HCAPTCHA_SECRET_KEY")
		if secretKey == "" {
			return nil, "", errors.New("HCAPTCHA_SECRET_KEY is required for hcaptcha provider")
		}
		siteKey := os.Getenv("HCAPTCHA_SITE_KEY")
		if siteKey == "" {
			return nil, "", errors.New("HCAPTCHA_SITE_KEY is required for hcaptcha provider")
		}
		return newHCaptchaProvider(secretKey), siteKey, nil
	case "none":
		return nil, "", nil
	default:
		return nil, "", fmt.Errorf("unsupported CAPTCHA provider: %s", provider)
	}
}

type hCaptchaConfig struct {
	secretKey string
	timeout   time.Duration
}

func newHCaptchaProvider(secretKey string) CaptchaProvider {
	return &hCaptchaConfig{
		secretKey: secretKey,
		timeout:   10 * time.Second,
	}
}
func (c *hCaptchaConfig) Name() string {
	return "hcaptcha"
}
func (c *hCaptchaConfig) Verify(responseToken, clientIP string) (bool, error) {
	if responseToken == "" {
		return false, nil
	}
	body, err := postCaptcha("hcaptcha", "https://api.hcaptcha.com/siteverify",
		c.secretKey, responseToken, clientIP)
	if err != nil {
		return false, err
	}
	var result struct {
		Success     bool     `json:"success"`
		ChallengeTS string   `json:"challenge_ts"`
		Hostname    string   `json:"hostname"`
		ErrorCodes  []string `json:"error-codes"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return false, fmt.Errorf("hcaptcha response parse: %w", err)
	}
	if !result.Success {
		return false, fmt.Errorf("hcaptcha failed: %v", result.ErrorCodes)
	}
	return true, nil
}
func (g *gateway) CaptchaMiddleware(next http.Handler) http.Handler {
	if g.captchaProvider == nil {
		return next
	}
	bypassSecret := os.Getenv("CAPTCHA_BYPASS_SECRET")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if bypassSecret != "" {
			provided := r.Header.Get("X-Captcha-Bypass")
			if subtle.ConstantTimeCompare([]byte(provided), []byte(bypassSecret)) == 1 {
				next.ServeHTTP(w, r)
				return
			}
		}
		token := r.Header.Get("X-Captcha-Token")
		if token != "" {
			clientIP := getClientIP(r)
			valid, err := g.captchaProvider.Verify(token, clientIP)
			if err != nil {
				g.log.Warn("CAPTCHA verification failed", zap.Error(err))
			}
			if valid {
				next.ServeHTTP(w, r)
				return
			}
		}
		mw := &captchaMiddleware{
			provider: g.captchaProvider,
			log:      g.log.Logger,
		}
		mw.WriteCaptchaRequired(w, g.captchaSiteKey)
	})
}
func (g *gateway) ValidateCaptcha(token, clientIP string) bool {
	if g.captchaProvider == nil || token == "" {
		return false
	}
	valid, err := g.captchaProvider.Verify(token, clientIP)
	if err != nil {
		g.log.Warn("CAPTCHA verification failed", zap.Error(err))
		return false
	}
	return valid
}
func getClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		return ip[:idx]
	}
	return ip
}
