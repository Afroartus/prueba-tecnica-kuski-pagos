package httpapi

import (
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"mime"
	"net/http"

	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/analysis"
)

const multipartOverhead = 64 << 10

var (
	errInvalidImage         = errors.New("invalid image")
	errImageTooLarge        = errors.New("image too large")
	errUnsupportedMediaType = errors.New("unsupported media type")
)

type UploadLimits struct {
	maxBytes  int64
	maxPixels int64
}

func NewUploadLimits(maxBytes, maxPixels int64) (UploadLimits, error) {
	if maxBytes <= 0 || maxBytes > math.MaxInt64-multipartOverhead || maxPixels <= 0 {
		return UploadLimits{}, errors.New("invalid image upload limits")
	}
	return UploadLimits{maxBytes: maxBytes, maxPixels: maxPixels}, nil
}

func (limits UploadLimits) readImage(w http.ResponseWriter, r *http.Request) (analysis.Image, error) {
	data, err := limits.readFile(w, r)
	if err != nil {
		return analysis.Image{}, err
	}
	contentType := http.DetectContentType(data)
	switch contentType {
	case "image/jpeg", "image/png":
	default:
		return analysis.Image{}, errUnsupportedMediaType
	}

	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 {
		return analysis.Image{}, errInvalidImage
	}
	if int64(config.Width) > limits.maxPixels/int64(config.Height) {
		return analysis.Image{}, errImageTooLarge
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return analysis.Image{}, errInvalidImage
	}
	return analysis.Image{
		Data:        data,
		ContentType: contentType,
	}, nil
}

func (limits UploadLimits) readFile(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "multipart/form-data" {
		return nil, errUnsupportedMediaType
	}
	if err != nil {
		return nil, errInvalidImage
	}

	r.Body = http.MaxBytesReader(w, r.Body, limits.maxBytes+multipartOverhead)
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, errInvalidImage
	}
	part, err := reader.NextRawPart()
	if err != nil {
		return nil, uploadError(err)
	}
	if part.FormName() != "image" || part.FileName() == "" {
		return nil, errInvalidImage
	}

	data, err := io.ReadAll(io.LimitReader(part, limits.maxBytes+1))
	if int64(len(data)) > limits.maxBytes {
		return nil, errImageTooLarge
	}
	if err != nil || len(data) == 0 {
		return nil, uploadError(err)
	}
	if _, err := reader.NextRawPart(); err != io.EOF {
		return nil, uploadError(err)
	}
	if _, err := io.Copy(io.Discard, r.Body); err != nil {
		return nil, uploadError(err)
	}
	return data, nil
}

func uploadError(err error) error {
	var sizeError *http.MaxBytesError
	if errors.As(err, &sizeError) {
		return errImageTooLarge
	}
	return errInvalidImage
}
