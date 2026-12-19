package main

import (
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/httpapi"
	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/imagga"
	"github.com/joho/godotenv"
)

type config struct {
	server   serverConfig
	uploads  httpapi.UploadLimits
	tagLimit int
	imagga   imagga.Config
}

type serverConfig struct {
	staticDir   string
	address     string
	readTimeout time.Duration
}

func loadConfig(path string) (config, error) {
	file, err := godotenv.Read(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return config{}, errors.New("cannot read or parse .env")
	}
	return parseConfig(func(key string) string {
		if value, ok := os.LookupEnv(key); ok {
			return value
		}
		return file[key]
	})
}

func parseConfig(get func(string) string) (config, error) {
	server, err := parseServerConfig(get)
	if err != nil {
		return config{}, err
	}
	uploads, err := parseUploadLimits(get)
	if err != nil {
		return config{}, err
	}
	tagLimit, err := strconv.Atoi(get("TAG_LIMIT"))
	if err != nil || tagLimit <= 0 {
		return config{}, errors.New("invalid TAG_LIMIT")
	}
	if get("AI_PROVIDER") != "imagga" {
		return config{}, errors.New("unsupported AI_PROVIDER")
	}
	provider, err := parseImaggaConfig(get)
	if err != nil {
		return config{}, err
	}
	return config{
		server:   server,
		uploads:  uploads,
		tagLimit: tagLimit,
		imagga:   provider,
	}, nil
}

func parseServerConfig(get func(string) string) (serverConfig, error) {
	host := get("APP_HOST")
	if net.ParseIP(host) == nil {
		return serverConfig{}, errors.New("APP_HOST must be an IP address")
	}
	port, err := strconv.ParseUint(get("APP_PORT"), 10, 16)
	if err != nil || port == 0 {
		return serverConfig{}, errors.New("APP_PORT must be between 1 and 65535")
	}
	readTimeout, err := time.ParseDuration(get("SERVER_READ_TIMEOUT"))
	if err != nil || readTimeout <= 0 {
		return serverConfig{}, errors.New("SERVER_READ_TIMEOUT must be a positive duration")
	}
	return serverConfig{
		staticDir:   get("STATIC_DIR"),
		address:     net.JoinHostPort(host, strconv.FormatUint(port, 10)),
		readTimeout: readTimeout,
	}, nil
}

func parseUploadLimits(get func(string) string) (httpapi.UploadLimits, error) {
	maxBytes, err := strconv.ParseInt(get("MAX_IMAGE_BYTES"), 10, 64)
	if err != nil || maxBytes <= 0 {
		return httpapi.UploadLimits{}, errors.New("invalid MAX_IMAGE_BYTES")
	}
	maxPixels, err := strconv.ParseInt(get("MAX_IMAGE_PIXELS"), 10, 64)
	if err != nil || maxPixels <= 0 {
		return httpapi.UploadLimits{}, errors.New("invalid MAX_IMAGE_PIXELS")
	}
	limits, err := httpapi.NewUploadLimits(maxBytes, maxPixels)
	if err != nil {
		return httpapi.UploadLimits{}, fmt.Errorf("MAX_IMAGE_BYTES or MAX_IMAGE_PIXELS: %w", err)
	}
	return limits, nil
}

func parseImaggaConfig(get func(string) string) (imagga.Config, error) {
	timeout, err := time.ParseDuration(get("PROVIDER_TIMEOUT"))
	if err != nil || timeout <= 0 {
		return imagga.Config{}, errors.New("PROVIDER_TIMEOUT must be a positive duration")
	}
	responseLimit, err := strconv.ParseInt(get("MAX_PROVIDER_RESPONSE_BYTES"), 10, 64)
	if err != nil || responseLimit <= 0 || responseLimit == math.MaxInt64 {
		return imagga.Config{}, errors.New("invalid MAX_PROVIDER_RESPONSE_BYTES")
	}
	for _, key := range []string{"IMAGGA_BASE_URL", "IMAGGA_API_KEY", "IMAGGA_API_SECRET", "IMAGGA_LANGUAGE"} {
		if strings.TrimSpace(get(key)) == "" {
			return imagga.Config{}, fmt.Errorf("%s is required", key)
		}
	}
	return imagga.Config{
		BaseURL:          get("IMAGGA_BASE_URL"),
		APIKey:           get("IMAGGA_API_KEY"),
		APISecret:        get("IMAGGA_API_SECRET"),
		Language:         get("IMAGGA_LANGUAGE"),
		Timeout:          timeout,
		MaxResponseBytes: responseLimit,
	}, nil
}
