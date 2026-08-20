package main

import (
	"log"
	"net/http"

	"github.com/ablxy/go-api/internal/config"
	"github.com/ablxy/go-api/internal/gateway"
)

func main() {
	cfg, err := config.FromEnv()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	h := gateway.NewProxyHandler(cfg.NewAPIBaseURL, cfg.NewAPIKey, http.DefaultClient)

	log.Printf("asr/tts gateway listening on :%s", cfg.Port)
	if err := http.ListenAndServe(":"+cfg.Port, h); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
