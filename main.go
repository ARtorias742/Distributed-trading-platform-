package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/artorias742/DTP/api"
	"github.com/artorias742/DTP/config"
	"github.com/artorias742/DTP/monitoring"
	"github.com/artorias742/DTP/network"
	"github.com/artorias742/DTP/recovery"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rs/zerolog/log"
)

func main() {
	// Initialize structured logging
	monitoring.InitLogging()
	logger := monitoring.GetLogger()
	logger.Info("Starting distributed trading platform", "date", time.Now().Format(time.RFC3339))

	// Load configuration from environment variables
	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to load configuration")
	}
	logger.Info("Configuration loaded",
		"peerID", cfg.PeerID,
		"listenAddr", cfg.ListenAddr,
		"seedNodes", cfg.SeedNodes)

	// Initialize Prometheus metrics
	monitoring.InitMetrics()
	logger.Info("Metrics initialized")

	// Context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start metrics server on :9090
	metricsServer := &http.Server{
		Addr:    ":9090",
		Handler: promhttp.Handler(),
	}
	go func() {
		logger.Info("Starting metrics server", "addr", ":9090")
		if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error().Err(err).Msg("Metrics server failed")
		}
	}()

	// Initialize peer node
	peer := network.NewPeer(cfg)

	// Start API server for user interaction
	apiServer := api.NewServer(peer)
	go apiServer.Start()

	// Graceful shutdown handling
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start peer with recovery mechanism
	go func() {
		if err := recovery.StartWithRecovery(peer); err != nil {
			logger.Fatal().Err(err).Msg("Failed to start peer with recovery")
		}
	}()

	// Wait for shutdown signal
	sig := <-sigChan
	logger.Info("Shutdown signal received", "signal", sig)

	// Cancel context to stop all operations
	cancel()

	// Graceful shutdown of metrics server
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := metricsServer.Shutdown(shutdownCtx); err != nil {
		logger.Error().Err(err).Msg("Metrics server forced shutdown")
	}

	// Close peer connections
	if err := peer.Close(); err != nil {
		logger.Error().Err(err).Msg("Error closing peer")
	}

	logger.Info("Graceful shutdown complete")
}