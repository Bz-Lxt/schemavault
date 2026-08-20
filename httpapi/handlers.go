package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/Bz-Lxt/schemavault/engine"
	"github.com/Bz-Lxt/schemavault/types"
)

// registerReq 是 POST /v1/subjects 与 POST /v1/compat 的请求体。
type registerReq struct {
	Subject string `json:"subject"`
	Schema  string `json:"schema"`
}

// handleHealth 返回 200 与引擎健康概要。
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.registry.Health(r.Context()))
}

// handleSubjects 处理主题的 GET（列表）与 POST（登记）。
func (s *Server) handleSubjects(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.listSubjects(w, r)
	case http.MethodPost:
		s.registerSubject(w, r)
	case http.MethodDelete:
		s.deprecateSubject(w, r)
	default:
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) listSubjects(w http.ResponseWriter, r *http.Request) {
	subject := r.URL.Query().Get("subject")
	if subject == "" {
		subs, err := s.registry.Subjects(r.Context())
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		if subs == nil {
			subs = []types.SubjectSummary{}
		}
		writeJSON(w, 200, map[string]any{"subjects": subs})
		return
	}
	vers, err := s.registry.List(r.Context(), subject)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	if vers == nil {
		vers = []types.Version{}
	}
	writeJSON(w, 200, map[string]any{"subject": subject, "versions": vers})
}

func (s *Server) registerSubject(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRegister(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	v, err := s.registry.Register(r.Context(), req.Subject, req.Schema)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, v)
}

func (s *Server) deprecateSubject(w http.ResponseWriter, r *http.Request) {
	subject := r.URL.Query().Get("subject")
	version := atoiDefault(r.URL.Query().Get("version"), 0)
	if subject == "" || version == 0 {
		writeJSON(w, 400, map[string]string{"error": "subject and version required"})
		return
	}
	if err := s.registry.Deprecate(r.Context(), subject, version); err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]string{"status": "deprecated", "subject": subject})
}

// handleCompat 处理 POST /v1/compat，返回兼容性与原因。
func (s *Server) handleCompat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	req, err := decodeRegister(r)
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": err.Error()})
		return
	}
	res, err := s.registry.Compat(r.Context(), req.Subject, req.Schema)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, engine.CompatResult(res))
}

// handleVersions 处理 GET /v1/versions，读取指定版本。
func (s *Server) handleVersions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	subject := r.URL.Query().Get("subject")
	version := atoiDefault(r.URL.Query().Get("version"), 0)
	if subject == "" || version == 0 {
		writeJSON(w, 400, map[string]string{"error": "subject and version required"})
		return
	}
	v, err := s.registry.Get(r.Context(), subject, version)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, v)
}

// handleRecent 处理 GET /v1/recent，按版本号升序返回某主题最近 limit 个版本。
func (s *Server) handleRecent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, 405, map[string]string{"error": "method not allowed"})
		return
	}
	subject := r.URL.Query().Get("subject")
	limit := atoiDefault(r.URL.Query().Get("limit"), 0)
	if subject == "" {
		writeJSON(w, 400, map[string]string{"error": "subject required"})
		return
	}
	vers, err := s.registry.Recent(r.Context(), subject, limit)
	if err != nil {
		writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
		return
	}
	if vers == nil {
		vers = []types.Version{}
	}
	writeJSON(w, 200, map[string]any{"subject": subject, "versions": vers})
}

// handleIndex 返回内嵌运维页。非根路径返回 404。
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(indexHTML)
}

// decodeRegister 解析登记请求体。
func decodeRegister(r *http.Request) (registerReq, error) {
	var req registerReq
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil && err != io.EOF {
		return req, err
	}
	req.Subject = strings.TrimSpace(req.Subject)
	return req, nil
}

// writeJSON 写出 JSON 响应。
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// atoiDefault 安全解析整数字符串，失败返回默认值。
func atoiDefault(s string, def int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	n := 0
	neg := false
	i := 0
	if s[0] == '-' {
		neg = true
		i = 1
	}
	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return def
		}
		n = n*10 + int(s[i]-'0')
	}
	if neg {
		n = -n
	}
	return n
}
