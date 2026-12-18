package imagga

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/analysis"
)

func testConfig() Config {
	return Config{
		APIKey:           "test-key",
		APISecret:        "test-secret",
		Language:         "es",
		Timeout:          2 * time.Second,
		MaxResponseBytes: 1024,
	}
}

func testClient(t *testing.T, cfg Config, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)
	cfg.BaseURL = server.URL
	client, err := NewClient(cfg, server.Client().Transport)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestNewClientRejectsInvalidConfig(t *testing.T) {
	for name, invalidate := range map[string]func(*Config){
		"malformed URL":     func(c *Config) { c.BaseURL = "https://%zz" },
		"missing host":      func(c *Config) { c.BaseURL = "https://" },
		"empty query":       func(c *Config) { c.BaseURL = "https://example.test?" },
		"path in base":      func(c *Config) { c.BaseURL = "https://example.test/v2/tags" },
		"query in base":     func(c *Config) { c.BaseURL = "https://example.test?lang=es" },
		"fragment in base":  func(c *Config) { c.BaseURL = "https://example.test#tags" },
		"user in base":      func(c *Config) { c.BaseURL = "https://user@example.test" },
		"insecure endpoint": func(c *Config) { c.BaseURL = "http://example.test" },
		"missing key":       func(c *Config) { c.APIKey = "" },
		"missing secret":    func(c *Config) { c.APISecret = "" },
		"blank language":    func(c *Config) { c.Language = " " },
		"no timeout":        func(c *Config) { c.Timeout = 0 },
		"no size limit":     func(c *Config) { c.MaxResponseBytes = 0 },
	} {
		cfg := testConfig()
		cfg.BaseURL = "https://example.test"
		invalidate(&cfg)
		if _, err := NewClient(cfg, nil); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestLabelUploadsImageAndNormalizesTags(t *testing.T) {
	cfg := testConfig()
	image := analysis.Image{Data: []byte{0x89, 0, 0xff}, ContentType: "image/png"}
	client := testClient(t, cfg, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.RequestURI() != "/v2/tags?language=es" {
			t.Error("unexpected request method, path or query")
		}
		key, secret, ok := r.BasicAuth()
		if !ok || key != cfg.APIKey || secret != cfg.APISecret {
			t.Error("missing or incorrect Basic authentication")
		}
		file, header, err := r.FormFile("image")
		if err != nil {
			t.Error(err)
			return
		}
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil || !bytes.Equal(data, image.Data) || header.Header.Get("Content-Type") != image.ContentType {
			t.Error("unexpected image content or media type")
		}
		io.WriteString(w, `{"status":{"type":"success"},"result":{"tags":[
			{"tag":{"es":" perro ","en":"dog"},"confidence":98},
			{"tag":{"en":"park"},"confidence":100},
			{"tag":{"es":"árbol"},"confidence":0}
		]}}`)
	})

	service, err := analysis.NewService(client, 3)
	if err != nil {
		t.Fatal(err)
	}
	got, err := service.Analyze(t.Context(), image)
	if err != nil {
		t.Fatal(err)
	}
	want := []analysis.Tag{
		{Label: "park", Confidence: 1},
		{Label: "perro", Confidence: 0.98},
		{Label: "árbol", Confidence: 0},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestLabelProviderResponses(t *testing.T) {
	const errorBody = `{"status":{"type":"error"},"result":{"tags":[]}}`
	const empty = `{"status":{"type":"success"},"result":{"tags":[]}}`
	tests := []struct {
		name   string
		status int
		body   string
		want   error
	}{
		{name: "empty at byte limit", status: 200, body: empty},
		{name: "one extra byte", status: 200, body: empty + " ", want: analysis.ErrProvider},
		{name: "invalid JSON", status: 200, body: "{", want: analysis.ErrProvider},
		{name: "error inside success", status: 200, body: errorBody, want: analysis.ErrProvider},
		{name: "redirect", status: 307, want: analysis.ErrProvider},
		{name: "unauthorized", status: 401, body: "private details", want: analysis.ErrProvider},
		{name: "forbidden", status: 403, want: analysis.ErrProvider},
		{name: "rate limit", status: 429, want: analysis.ErrProviderUnavailable},
		{name: "internal error", status: 500, want: analysis.ErrProvider},
		{name: "unavailable", status: 503, want: analysis.ErrProviderUnavailable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := testConfig()
			cfg.MaxResponseBytes = int64(len(empty))
			client := testClient(t, cfg, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v2/tags" {
					t.Error("followed redirect")
				}
				w.Header().Set("Location", "/other")
				w.WriteHeader(tt.status)
				io.WriteString(w, tt.body)
			})
			got, err := client.Label(t.Context(), analysis.Image{ContentType: "image/jpeg"})
			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
			if err == nil && (got == nil || len(got) != 0) {
				t.Errorf("expected empty list, got %#v", got)
			}
			if err != nil && (strings.Contains(err.Error(), "private details") ||
				strings.Contains(err.Error(), cfg.APISecret)) {
				t.Error("leaked provider details")
			}
		})
	}
}

func TestDecodeTagsRejectsInvalidResults(t *testing.T) {
	for _, tags := range []string{
		`null`,
		`[{"tag":{"es":"perro"}}]`,
		`[{"tag":{"es":"perro"},"confidence":null}]`,
		`[{"tag":{"es":"perro"},"confidence":"98"}]`,
		`[{"tag":{"es":"perro"},"confidence":-1}]`,
		`[{"tag":{"es":"perro"},"confidence":101}]`,
		`[{"tag":{"es":" "},"confidence":98}]`,
	} {
		body := `{"status":{"type":"success"},"result":{"tags":` + tags + `}}`
		if _, err := decodeTags([]byte(body), "es"); !errors.Is(err, analysis.ErrProvider) {
			t.Errorf("expected provider error for %s, got %v", tags, err)
		}
	}
}

func TestLabelRespectsCancellationAndTimeout(t *testing.T) {
	cfg := testConfig()
	cfg.Timeout = 100 * time.Millisecond
	client := testClient(t, cfg, func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	})

	image := analysis.Image{ContentType: "image/jpeg"}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := client.Label(ctx, image); !errors.Is(err, context.Canceled) {
		t.Errorf("expected cancellation, got %v", err)
	}
	if _, err := client.Label(t.Context(), image); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected timeout, got %v", err)
	}
}
