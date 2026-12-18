package imagga

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strings"
	"time"

	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/analysis"
)

const tagsPath = "/v2/tags"

type Config struct {
	BaseURL          string
	APIKey           string
	APISecret        string
	Language         string
	Timeout          time.Duration
	MaxResponseBytes int64
}

type Client struct {
	tagsURL string
	config  Config
	http    *http.Client
}

func NewClient(cfg Config, transport http.RoundTripper) (*Client, error) {
	base, err := url.Parse(cfg.BaseURL)
	if err != nil || !isValidBaseURL(base) {
		return nil, errors.New("invalid Imagga HTTPS base URL")
	}
	if strings.TrimSpace(cfg.APIKey) == "" || strings.TrimSpace(cfg.APISecret) == "" {
		return nil, errors.New("missing Imagga credentials")
	}
	if strings.TrimSpace(cfg.Language) == "" || cfg.Timeout <= 0 {
		return nil, errors.New("invalid Imagga language or timeout")
	}
	if cfg.MaxResponseBytes <= 0 || cfg.MaxResponseBytes == math.MaxInt64 {
		return nil, errors.New("invalid provider response limit")
	}

	endpoint := base.JoinPath(tagsPath)
	query := endpoint.Query()
	query.Set("language", cfg.Language)
	endpoint.RawQuery = query.Encode()

	client := &http.Client{
		Transport: transport,
		Timeout:   cfg.Timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return &Client{
		config:  cfg,
		http:    client,
		tagsURL: endpoint.String(),
	}, nil
}

func isValidBaseURL(base *url.URL) bool {
	isHTTPS := base.Scheme == "https"
	hasHost := base.Hostname() != ""
	hasCredentials := base.User != nil
	path := base.EscapedPath()
	hasPath := path != "" && path != "/"
	hasQuery := base.RawQuery != "" || base.ForceQuery
	hasFragment := base.Fragment != ""

	return isHTTPS &&
		hasHost &&
		!hasCredentials &&
		!hasPath &&
		!hasQuery &&
		!hasFragment
}

func (c *Client) Label(ctx context.Context, image analysis.Image) ([]analysis.Tag, error) {
	req, err := c.newRequest(ctx, image)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot prepare upload", analysis.ErrProvider)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, requestError(ctx, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
		return nil, analysis.ErrProviderUnavailable
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: HTTP %d", analysis.ErrProvider, resp.StatusCode)
	}

	limit := c.config.MaxResponseBytes
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, requestError(ctx, err)
	}
	if int64(len(body)) > limit {
		return nil, analysis.ErrProvider
	}
	return decodeTags(body, c.config.Language)
}

func (c *Client) newRequest(ctx context.Context, image analysis.Image) (*http.Request, error) {
	var filename string
	switch image.ContentType {
	case "image/jpeg":
		filename = "image.jpg"
	case "image/png":
		filename = "image.png"
	default:
		return nil, errors.New("unsupported image type")
	}

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {multipart.FileContentDisposition("image", filename)},
		"Content-Type":        {image.ContentType},
	})
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(image.Data); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.tagsURL, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.SetBasicAuth(c.config.APIKey, c.config.APISecret)
	return req, nil
}

func requestError(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return context.DeadlineExceeded
	}
	return analysis.ErrProvider
}
