package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	googleIssuer      = "https://accounts.google.com"
	googleTokenInfo   = "https://oauth2.googleapis.com/tokeninfo"
	metadataPathRoot  = "/.well-known/oauth-protected-resource"
	mcpEndpoint       = "/mcp"
	tokenInfoTimeout  = 5 * time.Second
	bearerPrefix      = "Bearer "
	emailVerifiedTrue = "true"
)

type googleAuth struct {
	clientID      string
	allowedEmails map[string]bool
	tokenInfoURL  string
	httpClient    *http.Client
}

type tokenInfo struct {
	Audience      string `json:"aud"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
}

func newGoogleAuth(clientID, allowedEmails string) *googleAuth {
	allowed := map[string]bool{}
	for _, email := range strings.Split(allowedEmails, ",") {
		if email = strings.ToLower(strings.TrimSpace(email)); email != "" {
			allowed[email] = true
		}
	}
	return &googleAuth{
		clientID:      clientID,
		allowedEmails: allowed,
		tokenInfoURL:  googleTokenInfo,
		httpClient:    &http.Client{Timeout: tokenInfoTimeout},
	}
}

func baseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + r.Host
}

func (a *googleAuth) serveMetadata(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"resource":                 baseURL(r) + mcpEndpoint,
		"authorization_servers":    []string{googleIssuer},
		"scopes_supported":         []string{"openid", "email"},
		"bearer_methods_supported": []string{"header"},
	})
}

func (a *googleAuth) unauthorized(w http.ResponseWriter, r *http.Request, reason string) {
	w.Header().Set("WWW-Authenticate", fmt.Sprintf(
		`Bearer resource_metadata="%s%s%s", scope="openid email"`, baseURL(r), metadataPathRoot, mcpEndpoint))
	http.Error(w, reason, http.StatusUnauthorized)
}

func (a *googleAuth) lookup(token string) (*tokenInfo, error) {
	resp, err := a.httpClient.PostForm(a.tokenInfoURL, url.Values{"access_token": {token}})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tokeninfo returned %d", resp.StatusCode)
	}
	var info tokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	return &info, nil
}

func (a *googleAuth) wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, metadataPathRoot) {
			a.serveMetadata(w, r)
			return
		}
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, bearerPrefix) {
			a.unauthorized(w, r, "missing bearer token")
			return
		}
		info, err := a.lookup(strings.TrimPrefix(header, bearerPrefix))
		if err != nil {
			a.unauthorized(w, r, "invalid token")
			return
		}
		if info.Audience != a.clientID || info.EmailVerified != emailVerifiedTrue {
			a.unauthorized(w, r, "token not issued for this server")
			return
		}
		if !a.allowedEmails[strings.ToLower(info.Email)] {
			http.Error(w, "user not allowed", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
