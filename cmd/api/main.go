// Command api starts the Multi-Tenant User Management System HTTP server.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/JUNAID-KT/mtums/internal/platform/config"
	"github.com/JUNAID-KT/mtums/internal/platform/database"
	"github.com/JUNAID-KT/mtums/internal/platform/logger"
	"github.com/JUNAID-KT/mtums/internal/platform/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	log := logger.New(os.Stdout, cfg.Env, cfg.LogLevel)

	pool, err := database.NewPool(ctx, cfg.DB)
	if err != nil {
		return err
	}
	defer pool.Close()
	log.Info("database connected", "max_conns", cfg.DB.MaxConns)

	router := server.NewRouter(log, pool)
	return server.Run(ctx, log, cfg.HTTP, router)
}
