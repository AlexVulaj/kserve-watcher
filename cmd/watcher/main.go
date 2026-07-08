package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/AlexVulaj/kserve-watcher/pkg/client"
	"github.com/AlexVulaj/kserve-watcher/pkg/watcher"
)

func main() {
	kubeconfig := flag.String("kube-config", "", "path to kubeconfig file (falls back to KUBECONFIG env, ~/.kube/config, then in-cluster)")
	logLevel := flag.String("log-level", "info", "log level (debug, info, warn, error)")
	flag.Parse()

	logger := setupLogger(*logLevel)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	config, err := client.NewConfig(*kubeconfig)
	if err != nil {
		logger.Error("failed to create kubernetes config", slog.String("error", err.Error()))
		os.Exit(1)
	}

	dynClient, err := client.NewDynamicClient(config)
	if err != nil {
		logger.Error("failed to create dynamic client", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger.Info("kserve-watcher starting")
	if err := watcher.Run(ctx, dynClient, logger); err != nil {
		logger.Error("watcher error", slog.String("error", err.Error()))
		os.Exit(1)
	}
	logger.Info("kserve-watcher stopped")
}

func setupLogger(level string) *slog.Logger {
	var logLevel slog.Level
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
}
