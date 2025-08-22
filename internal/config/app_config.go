package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Kafka            KafkaConfig
	TargetServiceURL string //mock api url
}

type KafkaConfig struct {
	BootstrapServers string
	Username         string
	Password         string
	SASLMechanism    string
	SecurityProtocol string
	GroupID          string
	Topic            string
	TopicDLQ         string
}

func Load() (*Config, error) {
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	requiredEnvVars := []string{
		"KAFKA_BOOTSTRAP_SERVERS",
		"KAFKA_USERNAME",
		"KAFKA_PASSWORD",
		"KAFKA_SASL_MECHANISM",
		"KAFKA_SECURITY_PROTOCOL",
		"KAFKA_GROUP_ID",
		"KAFKA_TOPIC",
		"KAFKA_TOPIC_DLQ",
		"TARGET_SERVICE_URL",
	}

	for _, envVar := range requiredEnvVars {
		if viper.GetString(envVar) == "" {
			return nil, fmt.Errorf("required environment variable %s is not set", envVar)
		}
	}

	config := &Config{
		Kafka: KafkaConfig{
			BootstrapServers: viper.GetString("KAFKA_BOOTSTRAP_SERVERS"),
			Username:         viper.GetString("KAFKA_USERNAME"),
			Password:         viper.GetString("KAFKA_PASSWORD"),
			SASLMechanism:    viper.GetString("KAFKA_SASL_MECHANISM"),
			SecurityProtocol: viper.GetString("KAFKA_SECURITY_PROTOCOL"),
			GroupID:          viper.GetString("KAFKA_GROUP_ID"),
			Topic:            viper.GetString("KAFKA_TOPIC"),
			TopicDLQ:         viper.GetString("KAFKA_TOPIC_DLQ"),
		},
		TargetServiceURL: viper.GetString("TARGET_SERVICE_URL"),
	}

	if err := validateKafkaConfig(config.Kafka); err != nil {
		return nil, fmt.Errorf("invalid Kafka configuration: %w", err)
	}

	return config, nil
}

func validateKafkaConfig(kafka KafkaConfig) error {
	if kafka.BootstrapServers == "" {
		return fmt.Errorf("KAFKA_BOOTSTRAP_SERVERS cannot be empty")
	}

	if kafka.Username == "" {
		return fmt.Errorf("KAFKA_USERNAME cannot be empty")
	}

	if kafka.Password == "" {
		return fmt.Errorf("KAFKA_PASSWORD cannot be empty")
	}

	if kafka.SecurityProtocol == "SASL_PLAINTEXT" && kafka.SASLMechanism != "SCRAM-SHA-256" {
		return fmt.Errorf("KAFKA_SASL_MECHANISM must be SCRAM-SHA-256 when using SASL_PLAINTEXT")
	}

	if kafka.SecurityProtocol != "SASL_PLAINTEXT" && kafka.SecurityProtocol != "PLAINTEXT" {
		return fmt.Errorf("KAFKA_SECURITY_PROTOCOL must be SASL_PLAINTEXT or PLAINTEXT")
	}

	if kafka.GroupID == "" {
		return fmt.Errorf("KAFKA_GROUP_ID cannot be empty")
	}

	if kafka.Topic == "" {
		return fmt.Errorf("KAFKA_TOPIC cannot be empty")
	}

	if kafka.TopicDLQ == "" {
		return fmt.Errorf("KAFKA_TOPIC_DLQ cannot be empty")
	}

	return nil
}
