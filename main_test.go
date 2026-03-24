package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestMuxRoutes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		path          string
		authHeader    string
		debugLogging  bool
		wantStatus    int
		wantBody      string
		wantLogSubstr string
	}{
		{
			name:       "auth authorized",
			path:       "/auth",
			authHeader: "Bearer secret-token",
			wantStatus: http.StatusOK,
			wantBody:   "ok\n",
		},
		{
			name:       "auth unauthorized",
			path:       "/auth",
			authHeader: "Bearer wrong-token",
			wantStatus: http.StatusUnauthorized,
			wantBody:   "unauthorized\n",
		},
		{
			name:       "healthz",
			path:       "/healthz",
			wantStatus: http.StatusOK,
			wantBody:   "ok\n",
		},
		{
			name:          "auth logs success when debug enabled",
			path:          "/auth",
			authHeader:    "Bearer secret-token",
			debugLogging:  true,
			wantStatus:    http.StatusOK,
			wantBody:      "ok\n",
			wantLogSubstr: "auth request succeeded",
		},
		{
			name:          "auth logs failure when debug enabled",
			path:          "/auth",
			authHeader:    "Bearer wrong-token",
			debugLogging:  true,
			wantStatus:    http.StatusUnauthorized,
			wantBody:      "unauthorized\n",
			wantLogSubstr: "auth request failed",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec, logs := serveRequest(t, tt.path, tt.authHeader, tt.debugLogging)

			if rec.Code != tt.wantStatus {
				t.Fatalf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}

			if got := rec.Body.String(); got != tt.wantBody {
				t.Fatalf("expected body %q, got %q", tt.wantBody, got)
			}

			assertLogContains(t, logs, tt.wantLogSubstr)
		})
	}
}

func TestGetExpectedToken(t *testing.T) {
	tests := []struct {
		name      string
		apiKey    string
		wantToken string
	}{
		{
			name:      "returns api key env var",
			apiKey:    "generic-token",
			wantToken: "generic-token",
		},
		{
			name:      "returns empty when unset",
			wantToken: "",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			setEnvVar(t, apiKeyEnvVar, tt.apiKey)

			got := getExpectedToken()

			if got != tt.wantToken {
				t.Fatalf("expected token %q, got %q", tt.wantToken, got)
			}
		})
	}
}

func serveRequest(t *testing.T, path, authHeader string, debugLogging bool) (*httptest.ResponseRecorder, string) {
	t.Helper()

	var logBuf bytes.Buffer
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}

	rec := httptest.NewRecorder()
	newMux("secret-token", log.New(&logBuf, "", 0), debugLogging).ServeHTTP(rec, req)
	return rec, logBuf.String()
}

func assertLogContains(t *testing.T, got, wantSubstring string) {
	t.Helper()

	if wantSubstring == "" {
		if got != "" {
			t.Fatalf("expected no log output, got %q", got)
		}
		return
	}

	if !strings.Contains(got, wantSubstring) {
		t.Fatalf("expected log containing %q, got %q", wantSubstring, got)
	}
}

func setEnvVar(t *testing.T, key, value string) {
	t.Helper()

	if value == "" {
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
		return
	}

	if err := os.Setenv(key, value); err != nil {
		t.Fatalf("set %s: %v", key, err)
	}
}
