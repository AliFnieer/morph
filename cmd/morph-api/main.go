package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/AliFnieer/morph/internal/httpapi"
	_ "github.com/AliFnieer/morph/internal/register"
)

var version = "dev"

func main() {
	cfg := httpapi.Config{
		Addr:           env("MORPH_API_ADDR", ":8080"),
		Version:        version,
		MaxUploadBytes: int64(envInt("MORPH_API_MAX_UPLOAD_MB", 100)) << 20,
		ArtifactTTL:    time.Duration(envInt("MORPH_API_ARTIFACT_TTL_MIN", 30)) * time.Minute,
		TempDir:        os.Getenv("MORPH_API_TEMP_DIR"),
		Origins:        splitList(env("MORPH_API_ORIGINS", "http://localhost:3000,http://127.0.0.1:3000")),
	}

	server, err := httpapi.New(cfg)
	if err != nil {
		slog.Error("could not create morph api", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	slog.Info("morph api listening",
		"addr", cfg.Addr,
		"version", cfg.Version,
		"maxUploadMB", cfg.MaxUploadBytes>>20,
		"artifactTtl", cfg.ArtifactTTL,
	)

	if err := server.Run(ctx); err != nil {
		slog.Error("morph api stopped", "error", err)
		os.Exit(1)
	}
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func envInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

func splitList(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
