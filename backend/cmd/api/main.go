package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"

	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/analysis"
	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/httpapi"
	"github.com/Afroartus/prueba-tecnica-kuski-pagos/backend/internal/imagga"
)

func main() {
	cfg, err := loadConfig("../.env")
	if err != nil {
		log.Fatal(err)
	}
	server, err := newServer(cfg, nil)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Starting API on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func newServer(cfg config, transport http.RoundTripper) (*http.Server, error) {
	labeler, err := imagga.NewClient(cfg.imagga, transport)
	if err != nil {
		return nil, fmt.Errorf("check IMAGGA_BASE_URL: %w", err)
	}
	service, err := analysis.NewService(labeler, cfg.tagLimit)
	if err != nil {
		return nil, err
	}
	return &http.Server{
		Addr:        cfg.server.address,
		Handler:     httpapi.NewRouter(service, cfg.uploads),
		ReadTimeout: cfg.server.readTimeout,
		IdleTimeout: cfg.server.readTimeout,
	}, nil
}
