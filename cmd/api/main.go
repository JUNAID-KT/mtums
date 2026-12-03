// Command api starts the Multi-Tenant User Management System HTTP server.
package main

import (
	"fmt"
	"os"

	"github.com/JUNAID-KT/mtums/internal/platform/config"
	"github.com/JUNAID-KT/mtums/internal/platform/logger"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	log := logger.New(os.Stdout, cfg.Env, cfg.LogLevel)
	log.Info("configuration loaded", "env", cfg.Env, "addr", cfg.HTTP.Addr)
	return nil
}
