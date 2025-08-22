package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"kafka-consumer-microservice/internal/domain/entities"
	"kafka-consumer-microservice/internal/domain/valueobjects"
	"kafka-consumer-microservice/internal/infrastructure/validation"
	"kafka-consumer-microservice/pkg/logger"

	"go.uber.org/zap"
)

type MessageProcessor struct {
	apiClient APIClient
	logger    *logger.Logger
	validator validation.PayloadValidator
}

type APIClient interface {
	Patch(ctx context.Context, payload []byte) error
}

func NewMessageProcessor(apiClient APIClient, logger *logger.Logger) *MessageProcessor {
	validator, err := validation.NewJSONSchemaValidator()
	if err != nil {
		logger.Fatal("Falha ao criar validador de schema", zap.String("error", err.Error()))
	}

	return &MessageProcessor{
		apiClient: apiClient,
		logger:    logger,
		validator: validator,
	}
}

func (mp *MessageProcessor) ProcessMessage(ctx context.Context, message []byte) error {
	// Gera ID de correlação para rastreamento
	correlationID := generateCorrelationID()
	log := mp.logger.WithCorrelationID(correlationID)

	log.Info("Iniciando processamento de mensagem",
		zap.Int("message_size", len(message)),
		zap.String("processing_stage", "start"))

	log.Debug("Validando estrutura do payload")
	orderPayload, err := mp.validator.(*validation.JSONSchemaValidator).ParsePayload(message)
	if err != nil {
		log.Error("Falha na validação do payload",
			zap.String("error", err.Error()),
			zap.String("processing_stage", "validation"))
		return fmt.Errorf("falha na validação do payload: %w", err)
	}

	log.Info("Validação do payload bem-sucedida",
		zap.String("order_id", orderPayload.OrdemDeVenda),
		zap.String("status", orderPayload.EtapaAtual),
		zap.String("processing_stage", "validation"))

	log.Debug("Criando entidades de domínio")
	orderID, err := valueobjects.NewOrderID(orderPayload.OrdemDeVenda)
	if err != nil {
		log.Error("ID do pedido inválido",
			zap.String("error", err.Error()),
			zap.String("processing_stage", "domain_creation"))
		return fmt.Errorf("ID do pedido inválido: %w", err)
	}

	status, err := valueobjects.NewStatus(orderPayload.EtapaAtual)
	if err != nil {
		log.Error("Status inválido",
			zap.String("error", err.Error()),
			zap.String("processing_stage", "domain_creation"))
		return fmt.Errorf("status inválido: %w", err)
	}

	order := entities.NewOrder(orderID, status)
	log.Info("Entidades de domínio criadas",
		zap.String("order_id", order.GetID().String()),
		zap.String("status", order.GetStatus().String()),
		zap.String("processing_stage", "domain_creation"))

	log.Debug("Encaminhando para serviço externo")
	startTime := time.Now()

	err = mp.apiClient.Patch(ctx, message)
	if err != nil {
		processingTime := time.Since(startTime)
		log.Error("Falha na chamada do serviço externo",
			zap.String("error", err.Error()),
			zap.String("processing_time", processingTime.String()),
			zap.String("processing_stage", "external_call"))
		return fmt.Errorf("falha na chamada do serviço externo: %w", err)
	}

	processingTime := time.Since(startTime)
	log.Info("Processamento de mensagem concluído com sucesso",
		zap.String("order_id", order.GetID().String()),
		zap.String("status", order.GetStatus().String()),
		zap.String("processing_time", processingTime.String()),
		zap.String("processing_stage", "complete"))

	return nil
}

func generateCorrelationID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
