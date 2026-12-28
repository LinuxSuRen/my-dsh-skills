package dashboard

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strings"
)

const contentSecurityPolicy = "default-src 'self'; script-src 'self'; " +
	"style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self' data:; " +
	"connect-src 'self'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// NewHandler builds the dashboard HTTP handler: a small JSON API under
// /api and the embedded single-page application everywhere else.
func NewHandler(store *Store, static fs.FS, logger *slog.Logger) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	h := &handler{store: store, static: static, logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", h.health)
	mux.HandleFunc("GET /api/state", h.getState)
	mux.HandleFunc("GET /api/skills/content", h.content)
	mux.HandleFunc("POST /api/skills/enable", h.enable)
	mux.HandleFunc("POST /api/skills/disable", h.disable)
	mux.HandleFunc("/api", h.apiNotFound)
	mux.HandleFunc("/api/", h.apiNotFound)
	mux.HandleFunc("/", h.staticFile)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		mux.ServeHTTP(w, r)
	})
}

type handler struct {
	store  *Store
	static fs.FS
	logger *slog.Logger
}

func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	h.writeData(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *handler) getState(w http.ResponseWriter, _ *http.Request) {
	state, err := h.store.State()
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeData(w, http.StatusOK, state)
}

func (h *handler) content(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	source := query.Get("source")
	name := query.Get("name")
	status := query.Get("status")
	if source == "" || name == "" || status == "" {
		h.writeError(w, invalidRequestError("缺少必要的查询参数"))
		return
	}
	content, err := h.store.Content(source, name, status)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeData(w, http.StatusOK, map[string]string{"content": content})
}

func (h *handler) enable(w http.ResponseWriter, r *http.Request) {
	h.setEnabled(w, r, true)
}

func (h *handler) disable(w http.ResponseWriter, r *http.Request) {
	h.setEnabled(w, r, false)
}

func (h *handler) setEnabled(w http.ResponseWriter, r *http.Request, enabled bool) {
	if !sameOrigin(r) {
		h.writeError(w, &Error{
			Code:    CodeOriginForbidden,
			Message: "请求来源不被允许",
			Status:  http.StatusForbidden,
		})
		return
	}

	var request struct {
		Source string `json:"source"`
		Name   string `json:"name"`
	}
	if err := decodeJSONBody(w, r, &request); err != nil {
		h.writeError(w, invalidRequestError("请求参数无效"))
		return
	}
	request.Source = strings.TrimSpace(request.Source)
	request.Name = strings.TrimSpace(request.Name)
	if request.Source == "" || request.Name == "" {
		h.writeError(w, invalidRequestError("请求参数无效"))
		return
	}

	state, err := h.store.SetEnabled(request.Source, request.Name, enabled)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.writeData(w, http.StatusOK, state)
}

func (h *handler) apiNotFound(w http.ResponseWriter, r *http.Request) {
	h.writeError(w, &Error{
		Code:    CodeNotFound,
		Message: "接口不存在",
		Status:  http.StatusNotFound,
	})
}

func (h *handler) staticFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		h.writeError(w, &Error{
			Code:    CodeInvalidRequest,
			Message: "请求方法不被允许",
			Status:  http.StatusMethodNotAllowed,
		})
		return
	}

	name := path.Clean(strings.TrimPrefix(r.URL.Path, "/"))
	if name == "." || name == "" || strings.HasPrefix(name, "..") {
		name = "index.html"
	}
	data, err := fs.ReadFile(h.static, name)
	if err != nil {
		// Single-page app: unknown paths fall back to the shell.
		name = "index.html"
		data, err = fs.ReadFile(h.static, name)
		if err != nil {
			h.logger.Error("read dashboard assets", "error", err)
			h.writeError(w, internalError(err))
			return
		}
	}

	if name == "index.html" {
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
	} else {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	contentType := mime.TypeByExtension(filepath.Ext(name))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodHead {
		return
	}
	if _, err := w.Write(data); err != nil {
		h.logger.Warn("write dashboard asset", "path", name, "error", err)
	}
}

func (h *handler) writeData(w http.ResponseWriter, status int, data any) {
	h.writeJSON(w, status, map[string]any{"data": data})
}

func (h *handler) writeError(w http.ResponseWriter, err error) {
	var apiErr *Error
	if !errors.As(err, &apiErr) {
		apiErr = internalError(err)
	}
	if apiErr.Cause != nil {
		h.logger.Error("dashboard request failed", "code", apiErr.Code, "error", apiErr.Cause)
	}
	h.writeJSON(w, apiErr.Status, map[string]any{
		"error": map[string]string{
			"code":    apiErr.Code,
			"message": apiErr.Message,
		},
	})
}

func (h *handler) writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		h.logger.Warn("write json response", "error", err)
	}
}

func decodeJSONBody(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing JSON data")
	}
	return nil
}

// sameOrigin rejects state-changing requests sent by another site, so
// a random web page cannot toggle skills on a local dashboard. Requests
// without an Origin header (curl, scripts) are allowed.
func sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Host == "" {
		return false
	}
	return strings.EqualFold(parsed.Host, r.Host)
}
