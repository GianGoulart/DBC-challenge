package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Logger struct {
	*zap.Logger
}

func New() *Logger {
	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.EncoderConfig.StacktraceKey = "stacktrace"

	config.Encoding = "json"

	if os.Getenv("LOG_LEVEL") != "" {
		level, err := zapcore.ParseLevel(os.Getenv("LOG_LEVEL"))
		if err == nil {
			config.Level = zap.NewAtomicLevelAt(level)
		}
	}

	logger, err := config.Build()
	if err != nil {
		panic("failed to create logger: " + err.Error())
	}

	return &Logger{logger}
}

func (l *Logger) WithCorrelationID(correlationID string) *Logger {
	return &Logger{l.With(zap.String("correlation_id", correlationID))}
}

func (l *Logger) WithMessageID(messageID string) *Logger {
	return &Logger{l.With(zap.String("message_id", messageID))}
}

func (l *Logger) WithOrderID(orderID string) *Logger {
	return &Logger{l.With(zap.String("order_id", orderID))}
}

func (l *Logger) WithProcessingStage(stage string) *Logger {
	return &Logger{l.With(zap.String("processing_stage", stage))}
}
