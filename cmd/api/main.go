package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	time "time"

	"github.com/burdeinyi/currency_rate/internal/application"
	"github.com/burdeinyi/currency_rate/internal/infrastructure/frankfurter"
	transport "github.com/burdeinyi/currency_rate/internal/transport/http"
)

func main() {
	logger := log.New(os.Stdout, "currency-rate ", log.LstdFlags|log.LUTC)
	primaryURL, err := providerURL("RATES_PROVIDER_URL", "https://api.frankfurter.dev")
	if err != nil {
		logger.Fatal(err)
	}
	primary := frankfurter.NewClient(frankfurter.Config{BaseURL: primaryURL, Timeout: 8 * time.Second})
	var rates application.RateProvider = primary
	if fallbackURL := os.Getenv("RATES_FALLBACK_PROVIDER_URL"); fallbackURL != "" {
		if _, err := url.ParseRequestURI(fallbackURL); err != nil {
			logger.Fatal("invalid RATES_FALLBACK_PROVIDER_URL")
		}
		rates = application.FallbackProvider{Primary: primary, Fallback: frankfurter.NewClient(frankfurter.Config{BaseURL: fallbackURL, Timeout: 8 * time.Second})}
	}
	handler := transport.NewHandler(application.NewConversionService(rates), rates, logger)

	server := &http.Server{
		Addr:              env("HTTP_ADDR", ":8080"),
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		logger.Printf("server started address=%s", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Printf("server failed: %v", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		logger.Printf("graceful shutdown failed: %v", err)
	}
}

func providerURL(key, fallback string) (string, error) {
	value := env(key, fallback)
	parsed, err := url.ParseRequestURI(value)
	if err != nil || parsed.Scheme != "https" {
		return "", fmt.Errorf("%s must be an HTTPS URL", key)
	}
	return value, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
