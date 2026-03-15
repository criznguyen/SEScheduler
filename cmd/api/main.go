package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/theio/sescheduler/internal/api"
	"github.com/theio/sescheduler/internal/config"
	"github.com/theio/sescheduler/internal/events"
	"github.com/theio/sescheduler/internal/store"
)

func main() {
	cfg := config.Load()
	if cfg.APIKey == "" {
		log.Print("warning: API_KEY not set; API will accept unauthenticated requests")
	}
	ctx := context.Background()
	st, err := store.NewPostgresStore(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer st.Close()
	if err := st.RunMigrations(ctx); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	eventBus, err := events.NewEventBus(events.BrokerConfig{
		BrokerType:      cfg.BrokerType,
		BrokerKafkaAddr: cfg.BrokerKafkaAddr,
		BrokerRabbitURL: cfg.BrokerRabbitURL,
	})
	if err != nil {
		log.Fatalf("event bus: %v", err)
	}
	handlers := api.NewHandlers(st, eventBus, cfg.APIKey)
	router := api.NewRouter(handlers, cfg.APIKey)
	port := cfg.HTTPPort
	if port <= 0 {
		port = 8080
	}
	srv := &http.Server{Addr: ":" + strconv.Itoa(port), Handler: router}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()
	log.Printf("API listening on %s", srv.Addr)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	if err := srv.Shutdown(context.Background()); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
