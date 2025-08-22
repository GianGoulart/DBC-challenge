package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"kafka-consumer-microservice/internal/config"
	"kafka-consumer-microservice/internal/infrastructure/kafka"
	"kafka-consumer-microservice/internal/infrastructure/http"
	"kafka-consumer-microservice/internal/services"
	"kafka-consumer-microservice/pkg/logger"
)

func main() {
	log := logger.New()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Falha ao carregar configuração", zap.String("error", err.Error()))
	}

	httpClient := http.NewClient(cfg.TargetServiceURL, log)

	messageProcessor := services.NewMessageProcessor(httpClient, log)

	consumer, err := kafka.NewConsumer(cfg.Kafka, log)
	if err != nil {
		log.Fatal("Falha ao criar Kafka consumer", zap.String("error", err.Error()))
	}
	defer consumer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		log.Info("shutdown ...", zap.String("signal", sig.String()))
		cancel()
	}()

	log.Info("Iniciando consumidor Kafka", 
		zap.String("topic", cfg.Kafka.Topic),
		zap.String("group_id", cfg.Kafka.GroupID),
		zap.String("target_url", cfg.TargetServiceURL))

	if err := consumer.Start(ctx, messageProcessor); err != nil {
		log.Fatal("Falha ao iniciar consumidor", zap.String("error", err.Error()))
	}

	log.Info("Consumidor Kafka parado graciosamente")
}
