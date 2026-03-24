package main

import (
	"context"
	"crypto/subtle"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	defaultListenAddr   = ":8080"
	shutdownGracePeriod = 10 * time.Second
	apiKeyEnvVar        = "API_KEY"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC)

	expectedToken := getExpectedToken()
	if expectedToken == "" {
		logger.Fatalf("%s is not set", apiKeyEnvVar)
	}

	addr := getEnv("LISTEN_ADDR", defaultListenAddr)
	debugRequestLog := getEnvBool("DEBUG_REQUEST_LOG")
	server := &http.Server{
		Addr:              addr,
		Handler:           newMux(expectedToken, logger, debugRequestLog),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Printf("listening on %s", addr)
		errCh <- server.ListenAndServe()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case <-ctx.Done():
		logger.Printf("shutdown signal received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownGracePeriod)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Fatalf("shutdown failed: %v", err)
		}
		logger.Printf("server stopped")
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(err)
		}
	}
}

func getExpectedToken() string {
	return os.Getenv(apiKeyEnvVar)
}

func newMux(expectedToken string, logger *log.Logger, debugRequestLog bool) http.Handler {
	expectedAuthHeader := "Bearer " + expectedToken
	mux := http.NewServeMux()

	mux.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte(expectedAuthHeader)) == 1 {
			if debugRequestLog {
				logger.Printf("auth request succeeded")
			}
			writePlainText(w, http.StatusOK, "ok\n")
			return
		}

		if debugRequestLog {
			logger.Printf("auth request failed")
		}
		writePlainText(w, http.StatusUnauthorized, "unauthorized\n")
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writePlainText(w, http.StatusOK, "ok\n")
	})

	return mux
}

func writePlainText(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body))
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvBool(key string) bool {
	switch os.Getenv(key) {
	case "1", "true", "TRUE", "True", "yes", "YES", "Yes", "on", "ON", "On":
		return true
	default:
		return false
	}
}
