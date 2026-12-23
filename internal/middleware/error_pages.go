package middleware

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/MAMUER/project/internal/logger"
	"go.uber.org/zap"
)

var errorPagesLog = logger.New("middleware")

var errorPagesDir string
var errorCSS string

func init() {
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		errorPagesDir = "web/static/errors"
		return
	}
	projectRoot := filepath.Join(filepath.Dir(filename), "..", "..")
	errorPagesDir = filepath.Join(projectRoot, "web", "static", "errors")

	cssPath := filepath.Join(errorPagesDir, "style.css")
	if cssData, err := os.ReadFile(cssPath); err == nil { // #nosec G304 -- CSS path is hardcoded via runtime.Caller, no user input
		errorCSS = string(cssData)
	}
}

type errorPageRecorder struct {
	http.ResponseWriter
	headers    http.Header
	body       *bytes.Buffer
	statusCode int
	wrote      bool
}

func (r *errorPageRecorder) Header() http.Header {
	if r.headers == nil {
		r.headers = make(http.Header)
	}
	return r.headers
}
func (r *errorPageRecorder) Write(b []byte) (int, error) {
	if !r.wrote {
		if r.statusCode == 0 {
			r.statusCode = http.StatusOK
		}
		r.wrote = true
	}
	return r.body.Write(b)
}
func (r *errorPageRecorder) WriteHeader(code int) {
	if !r.wrote {
		r.statusCode = code
	}
}
func (r *errorPageRecorder) replay(code int, body []byte) {
	if r.headers != nil {
		for k, v := range r.headers {
			r.ResponseWriter.Header()[k] = v
		}
	}
	r.ResponseWriter.WriteHeader(code)
	if _, writeErr := r.ResponseWriter.Write(body); writeErr != nil {
		errorPagesLog.Warn("Failed to replay error page response", zap.Error(writeErr))
	}
}

func serveErrorPage(w http.ResponseWriter, recorder *errorPageRecorder, status int) {
	// Only dedicated error statuses have HTML pages. Everything else falls back to replay.
	switch status {
	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound,
		http.StatusMethodNotAllowed, http.StatusConflict, http.StatusUnprocessableEntity,
		http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable,
		http.StatusInternalServerError:
	default:
		recorder.replay(status, recorder.body.Bytes())
		return
	}
	file := errorPageFileForStatus(status)
	data, readErr := os.ReadFile(file) // #nosec G304 -- file path is hardcoded via errorPageFileForStatus, no user input
	if readErr != nil {
		recorder.replay(status, recorder.body.Bytes())
		return
	}
	// Inline CSS into HTML so styles work regardless of request URL
	html := inlineCSS(data)
	if recorder.headers != nil {
		for k, v := range recorder.headers {
			w.Header()[k] = v
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(status)
	if _, writeErr := w.Write(html); writeErr != nil {
		errorPagesLog.Warn("Failed to write error page", zap.Error(writeErr))
	}
}
func ErrorPages(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recorder := &errorPageRecorder{
			ResponseWriter: w,
			body:           &bytes.Buffer{},
		}
		next.ServeHTTP(recorder, r)
		status := recorder.statusCode
		if status == 0 {
			status = http.StatusOK
		}
		accept := r.Header.Get("Accept")
		wantsHTML := strings.Contains(accept, "text/html")
		if wantsHTML && status >= http.StatusBadRequest {
			serveErrorPage(w, recorder, status)
			return
		}
		recorder.replay(status, recorder.body.Bytes())
	})
}
func errorPageFileForStatus(status int) string {
	switch status {
	case http.StatusBadRequest:
		return filepath.Join(errorPagesDir, "400.html")
	case http.StatusUnauthorized:
		return filepath.Join(errorPagesDir, "401.html")
	case http.StatusForbidden:
		return filepath.Join(errorPagesDir, "403.html")
	case http.StatusNotFound:
		return filepath.Join(errorPagesDir, "404.html")
	case http.StatusMethodNotAllowed:
		return filepath.Join(errorPagesDir, "405.html")
	case http.StatusConflict:
		return filepath.Join(errorPagesDir, "409.html")
	case http.StatusUnprocessableEntity:
		return filepath.Join(errorPagesDir, "422.html")
	case http.StatusTooManyRequests:
		return filepath.Join(errorPagesDir, "429.html")
	case http.StatusBadGateway:
		return filepath.Join(errorPagesDir, "502.html")
	case http.StatusServiceUnavailable:
		return filepath.Join(errorPagesDir, "503.html")
	default:
		return filepath.Join(errorPagesDir, "500.html")
	}
}

func WriteErrorPage(w http.ResponseWriter, status int) {
	file := errorPageFileForStatus(status)
	data, readErr := os.ReadFile(file) // #nosec G304 -- file path is hardcoded via errorPageFileForStatus, no user input
	if readErr != nil {
		http.Error(w, http.StatusText(status), status)
		return
	}
	html := inlineCSS(data)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(status)
	if _, writeErr := w.Write(html); writeErr != nil {
		errorPagesLog.Warn("Failed to write error page", zap.Error(writeErr))
	}
}

// inlineCSS replaces the <style id="error-css"> placeholder with the actual CSS content.
func inlineCSS(html []byte) []byte {
	placeholder := []byte(`<style id="error-css">/* error page styles inlined by server */</style>`)
	replacement := []byte(`<style>` + errorCSS + `</style>`)
	return bytes.Replace(html, placeholder, replacement, 1)
}
