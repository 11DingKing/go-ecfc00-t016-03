package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hualong-pecms/internal/app"
	"hualong-pecms/internal/store"
	"hualong-pecms/internal/transport"
	"hualong-pecms/internal/worker"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "49480"
	}

	interval := 5 * time.Second
	if v := os.Getenv("WORKER_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			interval = d
		}
	}

	st := store.New(time.Now)
	svc := app.New(st)
	wkr := worker.New(st, interval)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go wkr.Run(ctx)

	handler := transport.NewHandler(svc)
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("shutting down...")
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		server.Shutdown(shutdownCtx)
		cancel()
	}()

	log.Printf("hualong-pecms listening on :%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}
