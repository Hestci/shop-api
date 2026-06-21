package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/live-lab/shop-api/internal/config"
	"github.com/live-lab/shop-api/internal/handlers"
	"github.com/live-lab/shop-api/internal/store"
)

func main() {
	cfg := config.Load()
	st := store.New(cfg.StartupDelay)
	srv := handlers.New(cfg, st)

	mux := http.NewServeMux()
	srv.Register(mux)

	addr := ":" + cfg.Port
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("shop-api listening on %s version=%s hostname=%s startup_delay=%s",
			addr, cfg.AppVersion, cfg.Hostname, cfg.StartupDelay)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown error: %v", err)
	}
	log.Println("shutdown complete")
}
