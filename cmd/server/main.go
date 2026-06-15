package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/alex/tron-resource-scanner/config"
	"github.com/alex/tron-resource-scanner/internal/service"
	"github.com/alex/tron-resource-scanner/internal/tgbot"
	"github.com/alex/tron-resource-scanner/internal/trongrid"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	tronClient := trongrid.NewClient(cfg.TronGrid.BaseURL, cfg.TronGrid.APIKey)
	scanner := service.NewScanner(tronClient)

	bot, err := tgbot.New(cfg.Telegram.Token, cfg.Telegram.Admins, scanner)
	if err != nil {
		log.Fatalf("create bot: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Println("starting telegram bot...")
	if err := bot.Run(ctx); err != nil && err != context.Canceled {
		log.Fatalf("bot stopped: %v", err)
	}
}
