package app

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"webhooker/api"
	"webhooker/api/handlers"
	"webhooker/config"
	loggerUtil "webhooker/internal/logger"
	"webhooker/internal/otel"
	"webhooker/internal/queue/inmemory"
	"webhooker/internal/schedule/delay"
	"webhooker/internal/services"
	"webhooker/internal/storage/posgres"
)

var (
	logger = loggerUtil.LoggerWithPrefix("app")
)

type App struct {
	Config *config.Config
}

func (a *App) Run() {

	logger.Info("App started")
	logger.Info("And wait for...")

	otel, err := otel.NewOtel()
	if err != nil {
		log.Fatalf("failed to create otel, %s", err)
	}
	logger.Info("Otel created")

	dbClient, err := posgres.NewPgClient(&a.Config.Postgress)
	if err != nil {
		log.Fatal("failed to create db client %w", err)
	}

	storageRegistry := posgres.NewStorageRegistry(dbClient.Client, nil)

	broker := inmemory.NewBroker()

	delay := delay.NewDelay()

	webhookService := services.NewWebhookService(broker, delay, storageRegistry)
	orderService := services.NewOrderService(storageRegistry)

	handlers := handlers.NewHandler(webhookService, orderService)

	server := api.NewHttpServer(8080, handlers.GetHandlers())

	err = server.Serve()
	if err != nil {
		log.Fatal("failed to serve, err: %w", err)
	}

	exit := make(chan os.Signal, 1)
	signal.Notify(exit, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)

	// shout down logic
	<-exit

	broker.Close()

	err = server.Shutdown(context.Background())
	if err != nil {
		logger.Error("failed to stop server", "err:", err)
	}

	<-delay.GracefulExit()

	err = dbClient.Close()
	if err != nil {
		logger.Error("failed to close db connection", "err:", err)
	}

	err = otel.Shutdown(context.Background())
	if err != nil {
		logger.Error("failed to close otel", "err:", err)
	}

	// err = loggerUtil.CloseFileLogger()
	// if err != nil {
	// 	log.Printf("failed to close logger, err: %s", err)
	// }

	logger.Info("App stopped")
}
