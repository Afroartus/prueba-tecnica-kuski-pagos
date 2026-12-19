package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/analysis"
)

type recordingLabeler struct {
	onCall func()
	calls  int
	image  analysis.Image
	ctx    context.Context
	tags   []analysis.Tag
	err    error
}

func (l *recordingLabeler) Label(ctx context.Context, img analysis.Image) ([]analysis.Tag, error) {
	l.calls++
	if l.onCall != nil {
		l.onCall()
	}
	l.ctx, l.image = ctx, img
	return l.tags, l.err
}

func performAnalysis(t *testing.T, req *http.Request, labeler analysis.Labeler, maxBytes int64) *httptest.ResponseRecorder {
	t.Helper()
	service, err := analysis.NewService(labeler, 2)
	if err != nil {
		t.Fatal(err)
	}
	limits, err := NewUploadLimits(maxBytes, 6)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	NewRouter(service, limits, nil).ServeHTTP(rec, req)
	return rec
}

func assertResponse(t *testing.T, rec *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if rec.Code != status || rec.Header().Get("Content-Type") != "application/json; charset=utf-8" {
		t.Fatalf("got %d %q, want %d JSON", rec.Code, rec.Header().Get("Content-Type"), status)
	}
	var got, want any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(body), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %s, want %s", rec.Body.String(), body)
	}
}

func TestAnalyzeImage(t *testing.T) {
	data := encodeImage(t, "jpeg")
	tests := []struct {
		name string
		tags []analysis.Tag
		want string
	}{
		{"empty", nil, `{"tags":[]}`},
		{"ranked and limited", []analysis.Tag{
			{Label: "Park", Confidence: 0.7},
			{Label: "Dog", Confidence: 0.9},
			{Label: "Grass", Confidence: 0.1},
		}, `{"tags":[{"label":"Dog","confidence":0.9},{"label":"Park","confidence":0.7}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			labeler := &recordingLabeler{tags: tt.tags}
			req := uploadRequest(t, data, "image").WithContext(t.Context())
			rec := performAnalysis(t, req, labeler, int64(len(data)))
			assertResponse(t, rec, http.StatusOK, tt.want)
			if labeler.calls != 1 || labeler.ctx != req.Context() {
				t.Fatal("expected one call with the request context")
			}
			if labeler.image.ContentType != "image/jpeg" || !bytes.Equal(labeler.image.Data, data) {
				t.Error("provider did not receive the original JPEG")
			}
		})
	}
}

func TestAnalyzeRejectsUploadsBeforeLabeling(t *testing.T) {
	data := encodeImage(t, "png")
	tests := []struct {
		name   string
		req    *http.Request
		status int
		code   string
	}{
		{"empty", uploadRequest(t, nil, "image"), 400, "invalid_image"},
		{"duplicate", uploadRequest(t, data, "image", "image"), 400, "invalid_image"},
		{"corrupt", uploadRequest(t, data[:9], "image"), 400, "invalid_image"},
		{"too large", uploadRequest(t, append(bytes.Clone(data), 0), "image"), 413, "image_too_large"},
		{"unsupported", uploadRequest(t, []byte("text"), "image"), 415, "unsupported_media_type"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			labeler := &recordingLabeler{}
			rec := performAnalysis(t, tt.req, labeler, int64(len(data)))
			assertResponse(t, rec, tt.status, fmt.Sprintf(`{"error":{"code":%q}}`, tt.code))
			if labeler.calls != 0 {
				t.Errorf("invalid upload triggered %d calls", labeler.calls)
			}
		})
	}
}

func TestAnalyzeHidesInternalErrors(t *testing.T) {
	data := encodeImage(t, "png")
	tests := []struct {
		err    error
		status int
		code   string
	}{
		{errors.New("private details"), 500, "internal_error"},
		{analysis.ErrProvider, 502, "provider_error"},
		{analysis.ErrProviderUnavailable, 503, "provider_unavailable"},
		{context.DeadlineExceeded, 504, "provider_timeout"},
	}
	for _, tt := range tests {
		t.Run(tt.code, func(t *testing.T) {
			labeler := &recordingLabeler{err: tt.err}
			rec := performAnalysis(t, uploadRequest(t, data, "image"), labeler, int64(len(data)))
			assertResponse(t, rec, tt.status, fmt.Sprintf(`{"error":{"code":%q}}`, tt.code))
		})
	}
}

func TestAnalyzeCanceledRequest(t *testing.T) {
	data := encodeImage(t, "png")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	labeler := &recordingLabeler{}
	req := uploadRequest(t, data, "image").WithContext(ctx)
	rec := performAnalysis(t, req, labeler, int64(len(data)))
	if labeler.calls != 0 || rec.Body.Len() != 0 {
		t.Error("canceled request triggered analysis or a response body")
	}
}

func TestAnalyzeCancellationDuringLabeling(t *testing.T) {
	data := encodeImage(t, "png")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	labeler := &recordingLabeler{onCall: cancel, err: context.Canceled}
	req := uploadRequest(t, data, "image").WithContext(ctx)
	rec := performAnalysis(t, req, labeler, int64(len(data)))
	if labeler.calls != 1 || rec.Body.Len() != 0 {
		t.Error("expected cancellation during analysis without a response body")
	}
}

func TestAnalyzeRecoversWithoutExposingPanic(t *testing.T) {
	data := encodeImage(t, "png")
	labeler := &recordingLabeler{onCall: func() { panic("private details") }}
	rec := performAnalysis(t, uploadRequest(t, data, "image"), labeler, int64(len(data)))
	assertResponse(t, rec, 500, `{"error":{"code":"internal_error"}}`)
}
