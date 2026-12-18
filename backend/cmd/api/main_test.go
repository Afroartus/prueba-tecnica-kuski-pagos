package main

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testEnv() map[string]string {
	return map[string]string{
		"APP_HOST":                    "127.0.0.1",
		"APP_PORT":                    "8080",
		"SERVER_READ_TIMEOUT":         "30s",
		"MAX_IMAGE_BYTES":             "1024",
		"MAX_IMAGE_PIXELS":            "100",
		"TAG_LIMIT":                   "1",
		"AI_PROVIDER":                 "imagga",
		"PROVIDER_TIMEOUT":            "3s",
		"MAX_PROVIDER_RESPONSE_BYTES": "4096",
		"IMAGGA_BASE_URL":             "https://example.invalid",
		"IMAGGA_LANGUAGE":             "es",
		"IMAGGA_API_KEY":              "test-key",
		"IMAGGA_API_SECRET":           "test-secret",
	}
}

func TestLoadConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	for k, v := range testEnv() {
		t.Setenv(k, v)
	}
	if _, err := loadConfig(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("APP_PORT=9090\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := loadConfig(path)
	if err != nil || cfg.server.address != "127.0.0.1:8080" {
		t.Fatalf("process environment should take precedence: %v", err)
	}
	if err := os.Unsetenv("APP_PORT"); err != nil {
		t.Fatal(err)
	}
	cfg, err = loadConfig(path)
	if err != nil || cfg.server.address != "127.0.0.1:9090" {
		t.Fatalf("expected port from file: %v", err)
	}
	if err := os.WriteFile(path, []byte("BAD!=private-value"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := loadConfig(path); err == nil || strings.Contains(err.Error(), "private-value") {
		t.Fatal("expected a sanitized file error")
	}
}

func TestRejectInvalidConfig(t *testing.T) {
	for _, tc := range []struct{ key, value string }{
		{"APP_HOST", "invalid"}, {"APP_PORT", "0"}, {"APP_PORT", "65536"},
		{"SERVER_READ_TIMEOUT", "-1s"}, {"PROVIDER_TIMEOUT", "invalid"},
		{"MAX_IMAGE_BYTES", "9223372036854775807"}, {"MAX_IMAGE_BYTES", "-1"},
		{"MAX_IMAGE_PIXELS", "0"}, {"TAG_LIMIT", "0"}, {"MAX_PROVIDER_RESPONSE_BYTES", "0"},
		{"AI_PROVIDER", "unknown"}, {"IMAGGA_BASE_URL", "http://example.invalid"},
		{"IMAGGA_API_KEY", ""}, {"IMAGGA_API_SECRET", " "}, {"IMAGGA_LANGUAGE", ""},
	} {
		t.Run(tc.key, func(t *testing.T) {
			env := testEnv()
			env[tc.key] = tc.value
			cfg, err := parseConfig(func(key string) string { return env[key] })
			if err == nil {
				_, err = newServer(cfg, nil)
			}
			if err == nil || !strings.Contains(err.Error(), tc.key) || strings.Contains(err.Error(), "test-secret") {
				t.Fatalf("expected safe error naming %s", tc.key)
			}
		})
	}
}

func TestAnalyzeWithLocalProvider(t *testing.T) {
	provider := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, secret, ok := r.BasicAuth()
		if r.URL.Path != "/v2/tags" {
			t.Error("unexpected provider path")
		}
		if !ok || key != "test-key" || secret != "test-secret" || r.URL.Query().Get("language") != "es" {
			t.Error("unexpected provider configuration")
		}
		_, _ = io.WriteString(w, `{"status":{"type":"success"},"result":{"tags":[{"tag":{"es":"Park"},"confidence":60},{"tag":{"es":"Dog"},"confidence":95}]}}`)
	}))
	defer provider.Close()
	env := testEnv()
	env["IMAGGA_BASE_URL"] = provider.URL + "/"
	cfg, err := parseConfig(func(key string) string { return env[key] })
	if err != nil {
		t.Fatal(err)
	}
	server, err := newServer(cfg, provider.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	if server.ReadTimeout != 30*time.Second || server.Addr != "127.0.0.1:8080" {
		t.Fatal("unexpected server settings")
	}
	api := httptest.NewServer(server.Handler)
	defer api.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("image", "sample.png")
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(part, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	resp, err := api.Client().Post(api.URL+"/api/analyze", writer.FormDataContentType(), &body)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || string(data) != `{"tags":[{"label":"Dog","confidence":0.95}]}` {
		t.Errorf("unexpected response: %d %s", resp.StatusCode, data)
	}
}
