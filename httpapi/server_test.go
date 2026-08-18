package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Bz-Lxt/schemavault/clock"
	"github.com/Bz-Lxt/schemavault/engine"
)

// newTestServer 打开临时目录引擎并构造服务。
func newTestServer(t *testing.T) *Server {
	t.Helper()
	clk := clock.NewStep(time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone()), time.Second)
	reg, err := engine.Open(t.TempDir(), engine.WithClock(clk))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = reg.Close() })
	return New(reg, ":0")
}

func TestHealthEndpoint(t *testing.T) {
	s := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("health = %d", rr.Code)
	}
	var m map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m["status"] != "ok" {
		t.Fatalf("status = %q", m["status"])
	}
}

func TestIndexReturnsHTML(t *testing.T) {
	s := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("index = %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct == "" || bytes.Contains([]byte(ct), []byte("json")) {
		t.Fatalf("content-type = %q", ct)
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("schemavault")) {
		t.Fatalf("index body missing title")
	}
}

func TestRegisterAndList(t *testing.T) {
	s := newTestServer(t)
	body := bytes.NewBufferString(`{"subject":"order.event","schema":"field id int required\nfield name string optional"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/subjects", body)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 201 {
		t.Fatalf("register = %d %s", rr.Code, rr.Body.String())
	}
	var v map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if num, _ := v["Version"].(float64); num != 1 {
		t.Fatalf("version = %v", v["Version"])
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/subjects?subject=order.event", nil)
	rr = httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("list = %d", rr.Code)
	}
	var out map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	vers, _ := out["versions"].([]any)
	if len(vers) != 1 {
		t.Fatalf("versions len = %d", len(vers))
	}
}

func TestGetVersion(t *testing.T) {
	s := newTestServer(t)
	registerOK(t, s, "order.event", "field id int required")
	req := httptest.NewRequest(http.MethodGet, "/v1/versions?subject=order.event&version=1", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("get = %d %s", rr.Code, rr.Body.String())
	}
	var v map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if v["Subject"] != "order.event" {
		t.Fatalf("subject = %v", v["Subject"])
	}
}

func TestGetMissingReturns404(t *testing.T) {
	s := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/versions?subject=none&version=1", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 404 {
		t.Fatalf("get missing = %d", rr.Code)
	}
}

func TestCompatEndpoint(t *testing.T) {
	s := newTestServer(t)
	registerOK(t, s, "order.event", "field id int required")
	// 兼容：拓宽 int->long，新增可选字段。
	body := bytes.NewBufferString(`{"subject":"order.event","schema":"field id long required\nfield name string optional"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/compat", body)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("compat = %d %s", rr.Code, rr.Body.String())
	}
	var res map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if ok, _ := res["OK"].(bool); !ok {
		t.Fatalf("expected compatible, got %v", res)
	}

	// 不兼容：改类型 int->string。
	body = bytes.NewBufferString(`{"subject":"order.event","schema":"field id string required"}`)
	req = httptest.NewRequest(http.MethodPost, "/v1/compat", body)
	rr = httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("compat = %d", rr.Code)
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &res); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if ok, _ := res["OK"].(bool); ok {
		t.Fatalf("expected incompatible, got ok")
	}
}

func TestDeprecateEndpoint(t *testing.T) {
	s := newTestServer(t)
	registerOK(t, s, "order.event", "field id int required")
	req := httptest.NewRequest(http.MethodDelete, "/v1/subjects?subject=order.event&version=1", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("deprecate = %d %s", rr.Code, rr.Body.String())
	}
	// 再次读取应标记废弃。
	req = httptest.NewRequest(http.MethodGet, "/v1/versions?subject=order.event&version=1", nil)
	rr = httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	var v map[string]any
	_ = json.Unmarshal(rr.Body.Bytes(), &v)
	if dep, _ := v["Deprecated"].(bool); !dep {
		t.Fatalf("expected deprecated")
	}
}

func TestSubjectsListAll(t *testing.T) {
	s := newTestServer(t)
	registerOK(t, s, "a", "field id int required")
	registerOK(t, s, "b", "field id int required")
	req := httptest.NewRequest(http.MethodGet, "/v1/subjects", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("subjects = %d", rr.Code)
	}
	var out map[string]any
	if err := json.Unmarshal(rr.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	subs, _ := out["subjects"].([]any)
	if len(subs) != 2 {
		t.Fatalf("subjects len = %d", len(subs))
	}
}

func registerOK(t *testing.T, s *Server, subject, body string) {
	t.Helper()
	b := bytes.NewBufferString(`{"subject":"` + subject + `","schema":"` + body + `"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/subjects", b)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 201 {
		t.Fatalf("register %s = %d %s", subject, rr.Code, rr.Body.String())
	}
}
