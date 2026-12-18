package httpapi

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"math"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewUploadLimits(t *testing.T) {
	for _, limits := range [][2]int64{{0, 1}, {-1, 1}, {1, 0}, {1, -1}, {math.MaxInt64, 1}} {
		if _, err := NewUploadLimits(limits[0], limits[1]); err == nil {
			t.Errorf("accepted limits %v", limits)
		}
	}
}

func encodeImage(t *testing.T, format string) []byte {
	t.Helper()
	var data bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 3, 2))
	var err error
	switch format {
	case "png":
		err = png.Encode(&data, img)
	case "jpeg":
		err = jpeg.Encode(&data, img, nil)
	default:
		t.Fatalf("unknown test format %s", format)
	}
	if err != nil {
		t.Fatal(err)
	}
	return data.Bytes()
}

func uploadRequest(t *testing.T, data []byte, fields ...string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, field := range fields {
		part, err := writer.CreateFormFile(field, "untrusted.png")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/analyze", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	return req
}

func TestReadImageAtExactLimits(t *testing.T) {
	for _, format := range []string{"jpeg", "png"} {
		t.Run(format, func(t *testing.T) {
			data := encodeImage(t, format)
			limits, err := NewUploadLimits(int64(len(data)), 6)
			if err != nil {
				t.Fatal(err)
			}
			req := uploadRequest(t, data, "image")
			got, err := limits.readImage(httptest.NewRecorder(), req)
			if err != nil {
				t.Fatal(err)
			}
			if got.ContentType != "image/"+format || !bytes.Equal(got.Data, data) {
				t.Errorf("unexpected image: %s (%d bytes)", got.ContentType, len(got.Data))
			}
		})
	}
}

func TestReadImageRejectsInvalidUploads(t *testing.T) {
	data := encodeImage(t, "png")
	size := int64(len(data))
	truncated := data[:len(data)-12]
	if _, _, err := image.DecodeConfig(bytes.NewReader(truncated)); err != nil {
		t.Fatalf("expected readable dimensions: %v", err)
	}
	raw := func(contentType, body string) *http.Request {
		req := httptest.NewRequest(http.MethodPost, "/api/analyze", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", contentType)
		return req
	}
	const form = "multipart/form-data; boundary=test"
	const header = "--test\r\nContent-Disposition: form-data; name=\"image\""
	const file = header + "; filename=\"image.png\"\r\n\r\n"
	const end = "\r\n--test--\r\n"
	padding := string(bytes.Repeat([]byte("a"), multipartOverhead))
	tests := []struct {
		name      string
		req       *http.Request
		maxPixels int64
		want      error
	}{
		{"wrong media type", raw("application/json", "{}"), 6, errUnsupportedMediaType},
		{"mixed multipart", raw("multipart/mixed; boundary=test", ""), 6, errUnsupportedMediaType},
		{"missing boundary", raw("multipart/form-data", ""), 6, errInvalidImage},
		{"invalid parameter", raw(form+"; broken", ""), 6, errInvalidImage},
		{"no parts", uploadRequest(t, nil), 6, errInvalidImage},
		{"empty file", uploadRequest(t, nil, "image"), 6, errInvalidImage},
		{"wrong field", uploadRequest(t, data, "photo"), 6, errInvalidImage},
		{"missing filename", raw(form, header+"\r\n\r\n"+string(data)+end), 6, errInvalidImage},
		{"duplicate", uploadRequest(t, data, "image", "image"), 6, errInvalidImage},
		{"extra field", uploadRequest(t, data, "image", "extra"), 6, errInvalidImage},
		{"missing closing boundary", raw(form, file+string(data)), 6, errInvalidImage},
		{"fake PNG", uploadRequest(t, []byte("not a PNG"), "image"), 6, errUnsupportedMediaType},
		{"corrupt header", uploadRequest(t, data[:9], "image"), 6, errInvalidImage},
		{"truncated content", uploadRequest(t, truncated, "image"), 6, errInvalidImage},
		{"one extra byte", uploadRequest(t, append(bytes.Clone(data), 0), "image"), 6, errImageTooLarge},
		{"one extra pixel", uploadRequest(t, data, "image"), 5, errImageTooLarge},
		{"pixels checked first", uploadRequest(t, truncated, "image"), 5, errImageTooLarge},
		{"oversized headers", raw(form, "--test\r\nX-Extra: "+padding+padding+"\r\n\r\n"+string(data)+end), 6, errImageTooLarge},
		{"oversized epilogue", raw(form, file+string(data)+end+padding), 6, errImageTooLarge},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limits, err := NewUploadLimits(size, tt.maxPixels)
			if err != nil {
				t.Fatal(err)
			}
			got, err := limits.readImage(httptest.NewRecorder(), tt.req)
			if !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
			if got.Data != nil || got.ContentType != "" {
				t.Error("rejected upload returned image data")
			}
		})
	}
}
