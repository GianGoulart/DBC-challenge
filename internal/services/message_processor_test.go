package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"kafka-consumer-microservice/pkg/logger"
)

type MockAPIClient struct {
	mock.Mock
}

func (m *MockAPIClient) Patch(ctx context.Context, payload []byte) error {
	args := m.Called(ctx, payload)
	return args.Error(0)
}

func TestMessageProcessor_ProcessMessage(t *testing.T) {
	logger := logger.New()

	tests := []struct {
		name          string
		payload       []byte
		expectError   bool
		expectedCalls int
	}{
		{
			name:          "Valid payload",
			payload:       []byte(`{"ordemDeVenda":"order123","etapaAtual":"FATURADO"}`),
			expectError:   false,
			expectedCalls: 1,
		},
		{
			name:          "Invalid JSON",
			payload:       []byte(`invalid json`),
			expectError:   true,
			expectedCalls: 0,
		},
		{
			name:          "Missing required field",
			payload:       []byte(`{"ordemDeVenda":"order123"}`),
			expectError:   true,
			expectedCalls: 0,
		},
		{
			name:          "Empty order ID",
			payload:       []byte(`{"ordemDeVenda":"","etapaAtual":"FATURADO"}`),
			expectError:   true,
			expectedCalls: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockAPI := new(MockAPIClient)

			if tt.expectedCalls > 0 {
				mockAPI.On("Patch", mock.Anything, tt.payload).Return(nil)
			}

		processor := NewMessageProcessor(mockAPI, logger)

		err := processor.ProcessMessage(context.Background(), tt.payload)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
			mockAPI.AssertNumberOfCalls(t, "Patch", tt.expectedCalls)
		})
	}
}

func TestMessageProcessor_ProcessMessage_APIFailure(t *testing.T) {
	logger := logger.New()
	mockAPI := new(MockAPIClient)
	processor := NewMessageProcessor(mockAPI, logger)

	validPayload := []byte(`{"ordemDeVenda":"order123","etapaAtual":"FATURADO"}`)
	mockAPI.On("Patch", mock.Anything, validPayload).Return(assert.AnError)

	err := processor.ProcessMessage(context.Background(), validPayload)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "chamada de serviço externo falhou")
	mockAPI.AssertExpectations(t)
}
