package middleware

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"io"
	"net/http"
)

func RemoveServerHeader(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Del("Server")
		next.ServeHTTP(w, r)
	})
}

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Del("Server")
		w.Header().Del("X-Powered-By")
		w.Header().Del("X-AspNet-Version")
		w.Header().Del("X-Go-Powered-By")

		w.Header().Set("X-XSS-Protection", "1; mode=block")

		w.Header().Set("X-Content-Type-Options", "nosniff")

		w.Header().Set("X-Frame-Options", "DENY")

		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")

		nonce := generateNonce()
		ctx := r.Context()
		ctx = context.WithValue(ctx, nonceContextKey{}, nonce)

		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self' 'nonce-"+nonce+"' https://challenges.cloudflare.com; "+
				"style-src 'self' https://cdnjs.cloudflare.com; "+
				"img-src 'self' data: https:; "+
				"font-src 'self' https://cdnjs.cloudflare.com; "+
				"connect-src 'self'; "+
				"frame-src https://challenges.cloudflare.com; "+
				"media-src 'self'; "+
				"object-src 'none'; "+
				"frame-ancestors 'none'; "+
				"base-uri 'self'; "+
				"form-action 'self'; "+
				"report-to csp-endpoint; "+
				"report-uri /api/security/csp-report;",
		)

		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")

		w.Header().Set("Cross-Origin-Opener-Policy", "same-origin")
		w.Header().Set("Cross-Origin-Embedder-Policy", "require-corp")

		if r.TLS != nil {
			w.Header().Set(
				"Strict-Transport-Security",
				"max-age=63072000; includeSubDomains; preload",
			)
		}

		if r.Header.Get("Authorization") != "" {
			w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, proxy-revalidate")
			w.Header().Set("Pragma", "no-cache")
			w.Header().Set("Expires", "0")
		}

		w.Header().Set("Report-To",
			`{"group":"csp-endpoint","max_age":31536000,"endpoints":[{"url":"/api/security/csp-report"}]}`,
		)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type nonceContextKey struct{}

func GetNonce(r *http.Request) string {
	v, ok := r.Context().Value(nonceContextKey{}).(string)
	if !ok {
		return ""
	}
	return v
}

func generateNonce() string {
	b := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, b); err != nil {
		panic("middleware: failed to generate CSP nonce: " + err.Error())
	}
	return base64.StdEncoding.EncodeToString(b)
}

func LogoutHeaders() http.Header {
	h := make(http.Header)
	h.Add("Set-Cookie", "session=; Max-Age=0; Path=/; HttpOnly; Secure; SameSite=Strict")
	h.Add("Set-Cookie", "refresh_token=; Max-Age=0; Path=/; HttpOnly; Secure; SameSite=Strict")
	h.Set("Cache-Control", "no-store, no-cache, must-revalidate")
	h.Set("Pragma", "no-cache")
	return h
}
