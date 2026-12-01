package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGoogleAuth(t *testing.T) {
	tokens := map[string]tokenInfo{
		"good":       {Audience: "client-1", Email: "Ana@Example.com", EmailVerified: "true"},
		"other-app":  {Audience: "client-2", Email: "ana@example.com", EmailVerified: "true"},
		"unverified": {Audience: "client-1", Email: "ana@example.com", EmailVerified: "false"},
		"stranger":   {Audience: "client-1", Email: "eve@example.com", EmailVerified: "true"},
	}
	tokenInfoServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info, ok := tokens[r.FormValue("access_token")]
		if !ok {
			http.Error(w, "invalid_token", http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(info)
	}))
	defer tokenInfoServer.Close()

	auth := newGoogleAuth("client-1", " ana@example.com , ")
	auth.tokenInfoURL = tokenInfoServer.URL
	handler := auth.wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))

	cases := []struct {
		name   string
		header string
		want   int
	}{
		{"no token", "", http.StatusUnauthorized},
		{"unknown token", "Bearer nope", http.StatusUnauthorized},
		{"token for another app", "Bearer other-app", http.StatusUnauthorized},
		{"unverified email", "Bearer unverified", http.StatusUnauthorized},
		{"email not allowed", "Bearer stranger", http.StatusForbidden},
		{"allowed user", "Bearer good", http.StatusTeapot},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodPost, "https://mcp.example.com/mcp", nil)
		if c.header != "" {
			req.Header.Set("Authorization", c.header)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != c.want {
			t.Errorf("%s: got %d, want %d", c.name, rec.Code, c.want)
		}
		if c.want == http.StatusUnauthorized && !strings.Contains(rec.Header().Get("WWW-Authenticate"), `resource_metadata="https://mcp.example.com/.well-known/oauth-protected-resource/mcp"`) {
			t.Errorf("%s: missing resource_metadata, got %q", c.name, rec.Header().Get("WWW-Authenticate"))
		}
	}

	req := httptest.NewRequest(http.MethodGet, "https://mcp.example.com/.well-known/oauth-protected-resource/mcp", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var meta struct {
		Resource             string   `json:"resource"`
		AuthorizationServers []string `json:"authorization_servers"`
	}
	json.NewDecoder(rec.Body).Decode(&meta)
	if meta.Resource != "https://mcp.example.com/mcp" || len(meta.AuthorizationServers) != 1 || meta.AuthorizationServers[0] != googleIssuer {
		t.Errorf("metadata: got %+v", meta)
	}
}
