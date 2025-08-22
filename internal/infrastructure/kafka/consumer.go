package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"kafka-consumer-microservice/internal/config"
	"kafka-consumer-microservice/pkg/logger"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"go.uber.org/zap"
)

type MessageProcessor interface {
	ProcessMessage(ctx context.Context, message []byte) error
}

type WorkerResult struct {
	Message *kafka.Message
	Error   error
	Retries int
}

type Consumer struct {
	consumer *kafka.Consumer
	config   config.KafkaConfig
	logger   *logger.Logger

	workerPool   chan struct{}       // Buffered channel para limitar workers
	messageQueue chan *kafka.Message // Buffered channel para mensagens
	resultQueue  chan WorkerResult   // Buffered channel para resultados

	ctx    context.Context
	cancel context.CancelFunc
	wg     sync.WaitGroup

	activeWorkers int32
	queueDepth    int32
}

func NewConsumer(kafkaConfig config.KafkaConfig, logger *logger.Logger) (*Consumer, error) {
	configMap := &kafka.ConfigMap{
		"bootstrap.servers":         kafkaConfig.BootstrapServers,
		"group.id":                  kafkaConfig.GroupID,
		"auto.offset.reset":         "earliest",
		"enable.auto.commit":        false, // Manual offset management
		"enable.partition.eof":      true,
		"session.timeout.ms":        30000,
		"heartbeat.interval.ms":     3000,
		"max.poll.interval.ms":      300000,
		"fetch.min.bytes":           1,
		"fetch.wait.max.ms":         500,
		"max.partition.fetch.bytes": 1048576,
		"receive.message.max.bytes": 100000000,
		"security.protocol":         kafkaConfig.SecurityProtocol,
		"sasl.mechanisms":           kafkaConfig.SASLMechanism,
		"sasl.username":             kafkaConfig.Username,
		"sasl.password":             kafkaConfig.Password,
	}

	consumer, err := kafka.NewConsumer(configMap)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar consumidor Kafka: %w", err)
	}
	err = consumer.Subscribe(kafkaConfig.Topic, nil)
	if err != nil {
		consumer.Close()
		return nil, fmt.Errorf("falha ao subscrever ao tópico %s: %w", kafkaConfig.Topic, err)
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Worker pool configuration
	workerCount := 10 // Número de workers concorrentes
	queueSize := 100  // Tamanho do buffer de mensagens

	logger.Info("Consumidor Kafka criado com sucesso",
		zap.String("topic", kafkaConfig.Topic),
		zap.String("group_id", kafkaConfig.GroupID),
		zap.String("bootstrap_servers", kafkaConfig.BootstrapServers),
		zap.Int("worker_count", workerCount),
		zap.Int("queue_size", queueSize))

	return &Consumer{
		consumer:     consumer,
		config:       kafkaConfig,
		logger:       logger,
		workerPool:   make(chan struct{}, workerCount),
		messageQueue: make(chan *kafka.Message, queueSize),
		resultQueue:  make(chan WorkerResult, queueSize),
		ctx:          ctx,
		cancel:       cancel,
	}, nil
}

// Start begins consuming messages with worker pool
func (c *Consumer) Start(ctx context.Context, processor MessageProcessor) error {
	c.logger.Info("Iniciando consumidor Kafka com worker pool",
		zap.String("topic", c.config.Topic),
		zap.Int("worker_count", cap(c.workerPool)),
		zap.Int("queue_size", cap(c.messageQueue)))

	c.startWorkers(processor)

	c.startResultProcessor()

	return c.startMessageReader(ctx)
}

func (c *Consumer) startWorkers(processor MessageProcessor) {
	workerCount := cap(c.workerPool)

	for i := 0; i < workerCount; i++ {
		c.wg.Add(1)
		go c.worker(i, processor)
	}

	c.logger.Info("Worker pool iniciado", zap.Int("worker_count", workerCount))
}

func (c *Consumer) worker(id int, processor MessageProcessor) {
	defer c.wg.Done()

	c.logger.Debug("Worker iniciado", zap.Int("worker_id", id))

	for {
		select {
		case <-c.ctx.Done():
			c.logger.Debug("Worker parando", zap.Int("worker_id", id))
			return
		case msg := <-c.messageQueue:
			if msg == nil {
				continue
			}

			c.workerPool <- struct{}{}
			result := c.processMessage(msg, processor)
			select {
			case c.resultQueue <- result:
			case <-c.ctx.Done():
				return
			}

			<-c.workerPool
		}
	}
}

func (c *Consumer) startResultProcessor() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()

		for {
			select {
			case <-c.ctx.Done():
				c.logger.Info("Processador de resultados parando")
				return
			case result := <-c.resultQueue:
				c.handleResult(result)
			}
		}
	}()
}

func (c *Consumer) startMessageReader(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			c.logger.Info("Sinal de shutdown recebido, parando leitor de mensagens")
			c.cancel()
			return nil
		case <-c.ctx.Done():
			return nil
		default:
			msg, err := c.consumer.ReadMessage(100 * time.Millisecond)
			if err != nil {
				if kafkaErr, ok := err.(kafka.Error); ok {
					if kafkaErr.Code() == kafka.ErrTimedOut {
						continue
					}
					if kafkaErr.Code() == kafka.ErrPartitionEOF {
						continue
					}
				}
				c.logger.Error("Erro ao ler mensagem", zap.String("error", err.Error()))
				continue
			}

			select {
			case c.messageQueue <- msg:
				c.logger.Debug("Mensagem enviada para fila de processamento",
					zap.String("topic", *msg.TopicPartition.Topic),
					zap.Int32("partition", msg.TopicPartition.Partition),
					zap.Int64("offset", int64(msg.TopicPartition.Offset)))
			case <-c.ctx.Done():
				return nil
			default:
				c.logger.Warn("Fila de mensagens cheia, mensagem descartada",
					zap.String("topic", *msg.TopicPartition.Topic),
					zap.Int32("partition", msg.TopicPartition.Partition),
					zap.Int64("offset", int64(msg.TopicPartition.Offset)))
			}
		}
	}
}

func (c *Consumer) processMessage(msg *kafka.Message, processor MessageProcessor) WorkerResult {
	messageID := generateMessageID(msg)
	log := c.logger.WithMessageID(messageID)

	log.Info("Processando mensagem",
		zap.String("topic", *msg.TopicPartition.Topic),
		zap.Int32("partition", msg.TopicPartition.Partition),
		zap.Int64("offset", int64(msg.TopicPartition.Offset)),
		zap.String("key", string(msg.Key)),
		zap.Int("value_size", len(msg.Value)))

	processCtx, cancel := context.WithTimeout(c.ctx, 30*time.Second)
	defer cancel()

	err := processor.ProcessMessage(processCtx, msg.Value)

	return WorkerResult{
		Message: msg,
		Error:   err,
		Retries: 0,
	}
}
func (c *Consumer) handleResult(result WorkerResult) {
	msg := result.Message
	log := c.logger.WithMessageID(generateMessageID(msg))

	if result.Error != nil {
		log.Error("Falha no processamento da mensagem",
			zap.String("error", result.Error.Error()),
			zap.String("topic", *msg.TopicPartition.Topic),
			zap.Int32("partition", msg.TopicPartition.Partition),
			zap.Int64("offset", int64(msg.TopicPartition.Offset)))

		if err := c.sendToDLQ(msg); err != nil {
			log.Error("Falha ao enviar mensagem para DLQ",
				zap.String("error", err.Error()),
				zap.String("dlq_topic", c.config.TopicDLQ))
		}

		return
	}

	if err := c.commitOffset(msg.TopicPartition); err != nil {
		log.Error("Falha ao commitar offset",
			zap.String("error", err.Error()),
			zap.Int32("partition", msg.TopicPartition.Partition),
			zap.Int64("offset", int64(msg.TopicPartition.Offset)))
		return
	}

	log.Info("Mensagem processada com sucesso",
		zap.String("topic", *msg.TopicPartition.Topic),
		zap.Int32("partition", msg.TopicPartition.Partition),
		zap.Int64("offset", int64(msg.TopicPartition.Offset)))
}

func (c *Consumer) sendToDLQ(msg *kafka.Message) error {
	producer, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": c.config.BootstrapServers,
		"security.protocol": c.config.SecurityProtocol,
		"sasl.mechanisms":   c.config.SASLMechanism,
		"sasl.username":     c.config.Username,
		"sasl.password":     c.config.Password,
	})
	if err != nil {
		return fmt.Errorf("falha ao criar produtor DLQ: %w", err)
	}
	defer producer.Close()

	dlqMessage := map[string]interface{}{
		"original_message":   string(msg.Value),
		"original_key":       string(msg.Key),
		"original_topic":     *msg.TopicPartition.Topic,
		"original_partition": msg.TopicPartition.Partition,
		"original_offset":    msg.TopicPartition.Offset,
		"timestamp":          time.Now().Unix(),
		"error_reason":       "processing_failed",
	}

	dlqPayload, err := json.Marshal(dlqMessage)
	if err != nil {
		return fmt.Errorf("falha ao serializar mensagem DLQ: %w", err)
	}

	err = producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &c.config.TopicDLQ,
			Partition: kafka.PartitionAny,
		},
		Value: dlqPayload,
	}, nil)

	if err != nil {
		return fmt.Errorf("falha ao enviar mensagem para DLQ: %w", err)
	}

	producer.Flush(5000)

	return nil
}

func (c *Consumer) commitOffset(tp kafka.TopicPartition) error {
	_, err := c.consumer.CommitMessage(&kafka.Message{
		TopicPartition: tp,
	})
	return err
}

func (c *Consumer) Close() error {
	c.logger.Info("Fechando consumidor Kafka com worker pool")
	c.cancel()

	c.logger.Info("Aguardando workers terminarem...")
	c.wg.Wait()

	c.logger.Info("Todos os workers terminaram")

	return c.consumer.Close()
}

func generateMessageID(msg *kafka.Message) string {
	return fmt.Sprintf("%s-%d-%d", *msg.TopicPartition.Topic, msg.TopicPartition.Partition, msg.TopicPartition.Offset)
}
