package main

import (
	"flag"
	telegramClient "go-telegram/clients/telegram"
	event_consumer "go-telegram/consumer/event-consumer"
	telegramEvent "go-telegram/enents/telegram"
	"go-telegram/storage/files"
	"log"
)

const (
	host        = "api.telegram.org"
	storagePath = "files_storage"
	batchSize   = 100
)

func main() {
	token := mustToken()

	tgClient := telegramClient.New(host, token)
	if tgClient == nil {
		log.Fatal("Failed to create Telegram client - token might be empty")
	}

	eventsProcessor := telegramEvent.New(
		tgClient,
		files.New(storagePath),
	)

	log.Print("service started")

	consumer := event_consumer.New(eventsProcessor, eventsProcessor, batchSize)
	if err := consumer.Start(); err != nil {
		log.Fatal("Service stopped!!!", err)
	}
}

func mustToken() string {
	token := flag.String(
		"tg-bot-token",
		"",
		"token for access to telegram bot",
	)

	flag.Parse()

	if *token == "" { // ← ПРАВИЛЬНАЯ ПРОВЕРКА!
		log.Fatal("token is not specified")
	}

	return *token
}
