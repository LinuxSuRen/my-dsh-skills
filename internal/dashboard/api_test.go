package dashboard

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func newTestHandler(t *testing.T) (*Store, Source, http.Handler) {
	t.Helper()
	store, agents := newTestStore(t)
	static := fstest.MapFS{
		"index.html":    &fstest.MapFile{Data: []byte("<!doctype html><title>askills dashboard</title>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('ok')")},
	}
	return store, agents, NewHandler(store, static, testLogger())
}

func doRequest(t *testing.T, handler http.Handler, method, target, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	request := httptest.NewRequest(method, target, reader)
	request.Host = "127.0.0.1:8090"
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func decodeState(t *testing.T, recorder *httptest.ResponseRecorder) State {
	t.Helper()
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data State `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode state: %v (body %s)", err, recorder.Body.String())
	}
	return envelope.Data
}

func decodeError(t *testing.T, recorder *httptest.ResponseRecorder) (code, message string) {
	t.Helper()
	var envelope struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode error: %v (body %s)", err, recorder.Body.String())
	}
	return envelope.Error.Code, envelope.Error.Message
}

func TestAPIStateAndHealth(t *testing.T) {
	_, _, handler := newTestHandler(t)

	health := doRequest(t, handler, http.MethodGet, "/api/health", "", nil)
	if health.Code != http.StatusOK {
		t.Fatalf("health status = %d", health.Code)
	}

	recorder := doRequest(t, handler, http.MethodGet, "/api/state", "", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("state status = %d", recorder.Code)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("state cache control = %q", got)
	}
}

func TestAPIDisableAndEnable(t *testing.T) {
	store, agents, handler := newTestHandler(t)
	writeSkill(t, agents.Path, "alpha", "Alpha skill.")

	origin := map[string]string{"Origin": "http://127.0.0.1:8090", "Content-Type": "application/json"}
	recorder := doRequest(t, handler, http.MethodPost, "/api/skills/disable", `{"source":"agents","name":"alpha"}`, origin)
	state := decodeState(t, recorder)
	if findSkill(t, state, "agents", "alpha").Status != StatusDisabled {
		t.Fatal("skill was not disabled")
	}

	recorder = doRequest(t, handler, http.MethodPost, "/api/skills/enable", `{"source":"agents","name":"alpha"}`, origin)
	state = decodeState(t, recorder)
	if findSkill(t, state, "agents", "alpha").Status != StatusEnabled {
		t.Fatal("skill was not enabled")
	}

	// Idempotent enable.
	recorder = doRequest(t, handler, http.MethodPost, "/api/skills/enable", `{"source":"agents","name":"alpha"}`, origin)
	decodeState(t, recorder)

	state, err := store.State()
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if state.Stats.Enabled != 1 {
		t.Errorf("enabled = %d", state.Stats.Enabled)
	}
}

func TestAPIRejectsCrossOriginMutation(t *testing.T) {
	_, _, handler := newTestHandler(t)
	recorder := doRequest(t, handler, http.MethodPost, "/api/skills/disable",
		`{"source":"agents","name":"alpha"}`,
		map[string]string{"Origin": "http://evil.example"})
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", recorder.Code)
	}
	if code, _ := decodeError(t, recorder); code != CodeOriginForbidden {
		t.Errorf("code = %q", code)
	}
}

func TestAPIRejectsInvalidRequests(t *testing.T) {
	_, _, handler := newTestHandler(t)
	origin := map[string]string{"Origin": "http://127.0.0.1:8090"}

	cases := []string{
		`not json`,
		`{"source":""}`,
		`{"source":"agents","name":"alpha","extra":true}`,
		`{"source":"agents","name":"alpha"} {"source":"agents","name":"alpha"}`,
	}
	for _, body := range cases {
		recorder := doRequest(t, handler, http.MethodPost, "/api/skills/disable", body, origin)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("body %q: status = %d, want 400", body, recorder.Code)
			continue
		}
		if code, _ := decodeError(t, recorder); code != CodeInvalidRequest {
			t.Errorf("body %q: code = %q", body, code)
		}
	}
}

func TestAPIBuiltinReadOnly(t *testing.T) {
	_, _, handler := newTestHandler(t)
	recorder := doRequest(t, handler, http.MethodPost, "/api/skills/disable",
		`{"source":"builtin","name":"arch-dev-workflow"}`,
		map[string]string{"Origin": "http://127.0.0.1:8090"})
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", recorder.Code)
	}
	if code, message := decodeError(t, recorder); code != CodeReadOnly || message == "" {
		t.Errorf("code = %q message = %q", code, message)
	}
}

func TestAPIContent(t *testing.T) {
	_, agents, handler := newTestHandler(t)
	writeSkill(t, agents.Path, "alpha", "Alpha skill.")

	recorder := doRequest(t, handler, http.MethodGet, "/api/skills/content?source=agents&name=alpha&status=enabled", "", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var envelope struct {
		Data struct {
			Content string `json:"content"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &envelope); err != nil {
		t.Fatalf("decode content: %v", err)
	}
	if !strings.Contains(envelope.Data.Content, "Alpha skill.") {
		t.Errorf("unexpected content: %q", envelope.Data.Content)
	}

	missing := doRequest(t, handler, http.MethodGet, "/api/skills/content?source=agents&name=alpha", "", nil)
	if missing.Code != http.StatusBadRequest {
		t.Errorf("missing params status = %d", missing.Code)
	}
}

func TestAPIStaticAssets(t *testing.T) {
	_, _, handler := newTestHandler(t)

	index := doRequest(t, handler, http.MethodGet, "/", "", nil)
	if index.Code != http.StatusOK {
		t.Fatalf("index status = %d", index.Code)
	}
	if !strings.Contains(index.Body.String(), "askills dashboard") {
		t.Errorf("unexpected index: %s", index.Body.String())
	}
	if index.Header().Get("Content-Security-Policy") == "" {
		t.Error("index is missing the content security policy")
	}
	if cache := index.Header().Get("Cache-Control"); cache != "no-cache" {
		t.Errorf("index cache control = %q", cache)
	}

	asset := doRequest(t, handler, http.MethodGet, "/assets/app.js", "", nil)
	if asset.Code != http.StatusOK || !strings.Contains(asset.Body.String(), "console.log") {
		t.Fatalf("asset status = %d body = %s", asset.Code, asset.Body.String())
	}
	if cache := asset.Header().Get("Cache-Control"); !strings.Contains(cache, "immutable") {
		t.Errorf("asset cache control = %q", cache)
	}

	route := doRequest(t, handler, http.MethodGet, "/skills/arch-dev-workflow", "", nil)
	if route.Code != http.StatusOK || !strings.Contains(route.Body.String(), "askills dashboard") {
		t.Fatalf("SPA fallback failed: %d %s", route.Code, route.Body.String())
	}

	apiMissing := doRequest(t, handler, http.MethodGet, "/api/unknown", "", nil)
	if apiMissing.Code != http.StatusNotFound {
		t.Errorf("unknown API status = %d", apiMissing.Code)
	}
	if code, _ := decodeError(t, apiMissing); code != CodeNotFound {
		t.Errorf("unknown API code = %q", code)
	}
}
