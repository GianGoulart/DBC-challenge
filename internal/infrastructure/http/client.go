package http

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
	"kafka-consumer-microservice/pkg/logger"
)

// APIClient interface
type APIClient interface {
	Patch(ctx context.Context, payload []byte) error
}

type Client struct {
	baseURL    string
	httpClient *http.Client
	logger     *logger.Logger
	maxRetries int
}

func NewClient(baseURL string, logger *logger.Logger) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 10,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		logger:     logger,
		maxRetries: 3,
	}
}

func (c *Client) Patch(ctx context.Context, payload []byte) error {
	var lastErr error

	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			// Backoff exponencial
			backoffDuration := time.Duration(attempt) * time.Second
			c.logger.Info("Tentando novamente", 
				zap.Int("attempt", attempt), 
				zap.String("backoff_duration", backoffDuration.String()))
			
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(backoffDuration):
			}
		}

		err := c.doPatch(ctx, payload)
		if err == nil {
			if attempt > 0 {
				c.logger.Info("Requisição bem-sucedida após nova tentativa", zap.Int("attempts", attempt+1))
			}
			return nil
		}

		lastErr = err
		c.logger.Warn("Requisição falhou", 
			zap.Int("attempt", attempt+1), 
			zap.String("error", err.Error()))

		// Não tenta novamente em erros de cliente (4xx)
		if isClientError(err) {
			c.logger.Error("Erro de cliente, não tentando novamente", zap.String("error", err.Error()))
			return err
		}
	}

	return fmt.Errorf("requisição falhou após %d tentativas: %w", c.maxRetries+1, lastErr)
}

// PATCH request
func (c *Client) doPatch(ctx context.Context, payload []byte) error {
	// IMPLEMENTAÇÃO MOCK - Apenas registra o payload e simula sucesso
	c.logger.Info("MOCK: Processando requisição PATCH", 
		zap.String("url", c.baseURL), 
		zap.String("payload", string(payload)),
		zap.String("method", "PATCH"),
	)
	
	// Simula tempo de processamento
	time.Sleep(100 * time.Millisecond)
	
	// Mock de resposta bem-sucedida
	c.logger.Info("MOCK: Requisição bem-sucedida", 
		zap.String("url", c.baseURL), 
		zap.String("response", "Pedido processado com sucesso"),
		zap.Int("status_code", 200),
	)
	
	return nil
}

func isClientError(err error) bool {
	// Esta é uma verificação simplificada - em uma implementação real,
	// você pode querer analisar a mensagem de erro para extrair códigos de status
	return false
}
