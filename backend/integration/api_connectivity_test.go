package integration

import (
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func requireIntegration(t *testing.T) {
	t.Helper()
	if os.Getenv("RUN_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_INTEGRATION_TESTS=1 to run integration tests")
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func waitForHTTP(url string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		resp, err := http.Get(url)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 500 {
				return nil
			}
		}
		time.Sleep(1 * time.Second)
	}
	return fmt.Errorf("backend did not become ready: %s", url)
}

func TestMainAPIFlow(t *testing.T) {
	requireIntegration(t)

	baseURL := envOrDefault("BACKEND_BASE_URL", "http://localhost:8080")
	if err := waitForHTTP(baseURL+"/health", 60*time.Second); err != nil {
		t.Fatalf("waitForHTTP failed: %v", err)
	}

	resp, err := http.Get(baseURL + "/health")
	if err != nil {
		t.Fatalf("GET /health failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	unique := time.Now().UnixNano()
	email := fmt.Sprintf("integration-%d@codeweave.dev", unique)
	password := "password123"

	signupPayload := map[string]string{
		"email":    email,
		"username": fmt.Sprintf("integration-user-%d", unique),
		"password": password,
	}
	signupBody, _ := json.Marshal(signupPayload)

	resp, err = http.Post(baseURL+"/api/v1/auth/signup", "application/json", bytes.NewReader(signupBody))
	if err != nil {
		t.Fatalf("POST /api/v1/auth/signup failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/v1/auth/signup status = %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	signinPayload := map[string]string{
		"email":    email,
		"password": password,
	}
	signinBody, _ := json.Marshal(signinPayload)

	resp, err = http.Post(baseURL+"/api/v1/auth/signin", "application/json", bytes.NewReader(signinBody))
	if err != nil {
		t.Fatalf("POST /api/v1/auth/signin failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/v1/auth/signin status = %d, want %d", resp.StatusCode, http.StatusOK)
	}

	var signinResp struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&signinResp); err != nil {
		t.Fatalf("decode signin response failed: %v", err)
	}
	if signinResp.AccessToken == "" {
		t.Fatal("signin response access_token is empty")
	}

	req, err := http.NewRequest(http.MethodGet, baseURL+"/api/v1/auth/me", nil)
	if err != nil {
		t.Fatalf("new GET /api/v1/auth/me request failed: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+signinResp.AccessToken)

	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET /api/v1/auth/me failed: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/v1/auth/me status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

func TestRedisAndPostgresConnectivity(t *testing.T) {
	requireIntegration(t)

	pgHost := envOrDefault("TEST_DB_HOST", "localhost")
	pgPort := envOrDefault("TEST_DB_PORT", "5432")
	pgUser := envOrDefault("TEST_DB_USER", "postgres")
	pgPassword := envOrDefault("TEST_DB_PASSWORD", "postgres")
	pgName := envOrDefault("TEST_DB_NAME", "codeweave")
	pgSSLMode := envOrDefault("TEST_DB_SSLMODE", "disable")

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s", pgHost, pgPort, pgUser, pgPassword, pgName, pgSSLMode)
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("postgres ping failed: %v", err)
	}

	redisHost := envOrDefault("TEST_REDIS_HOST", "localhost")
	redisPort := envOrDefault("TEST_REDIS_PORT", "6379")

	conn, err := net.DialTimeout("tcp", net.JoinHostPort(redisHost, redisPort), 5*time.Second)
	if err != nil {
		t.Fatalf("redis dial failed: %v", err)
	}
	defer conn.Close()

	if _, err := conn.Write([]byte("*1\r\n$4\r\nPING\r\n")); err != nil {
		t.Fatalf("redis ping write failed: %v", err)
	}

	if err := conn.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatalf("set redis read deadline failed: %v", err)
	}

	line, err := bufio.NewReader(conn).ReadString('\n')
	if err != nil {
		t.Fatalf("redis ping read failed: %v", err)
	}
	if line != "+PONG\r\n" {
		t.Fatalf("redis ping response = %q, want +PONG\\r\\n", line)
	}
}
