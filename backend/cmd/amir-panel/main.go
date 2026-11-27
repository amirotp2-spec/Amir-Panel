// Amir Panel — self-hosted Xray VPN management panel.
package main

import (
	"log/slog"
	"os"

	"amirpanel/internal/app"
	"amirpanel/internal/config"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg := config.Load()
	if err := app.Run(cfg, logger); err != nil {
		logger.Error("fatal", "err", err)
		os.Exit(1)
	}
}
