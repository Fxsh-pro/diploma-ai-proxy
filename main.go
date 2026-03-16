package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/loadforge/ai/api"
	"github.com/loadforge/ai/client"
	"github.com/loadforge/ai/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[Startup] config error: %v", err)
	}

	yandexClient := client.NewYandexClient(cfg.YandexAPIKey, cfg.YandexFolderID, cfg.YandexPromptID)
	masterClient := client.NewMasterClient(cfg.MasterURL)

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: api.NewServer(yandexClient, masterClient).Router(),
	}

	go func() {
		log.Printf("[Startup] loadforge-ai listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[Server] %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("[Shutdown] shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("[Shutdown] %v", err)
	}
	log.Println("[Shutdown] done")
}
