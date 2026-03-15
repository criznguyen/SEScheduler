package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/theio/sescheduler/internal/config"
	"github.com/theio/sescheduler/internal/store"
	"github.com/theio/sescheduler/internal/worker"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	st, err := store.NewPostgresStore(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer st.Close()

	runner := worker.NewRunner(st, 10*time.Second)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	go runner.Run(ctx)
	log.Print("worker started; polling for due jobs")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	cancel()
	log.Print("worker stopped")
}
