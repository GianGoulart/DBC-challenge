.PHONY: build test clean run docker-build docker-run docker-stop help

# Variables
BINARY_NAME=kafka-consumer
DOCKER_IMAGE=kafka-consumer-microservice

# Build the application
build:
	@echo "Compilando aplicação..."
	go build -o bin/$(BINARY_NAME) ./cmd/consumer

# Run tests
test:
	@echo "Executando testes..."
	go test -v ./...

# Run tests with coverage
test-coverage:
	@echo "Executando testes com cobertura..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Relatório de cobertura gerado: coverage.html"

# Clean build artifacts
clean:
	@echo "Limpando artefatos de build..."
	rm -rf bin/
	rm -f coverage.out coverage.html

# Run the application locally
run:
	@echo "Executando aplicação..."
	go run ./cmd/consumer

# Format code
fmt:
	@echo "Formatando código..."
	go fmt ./...

# Lint code
lint:
	@echo "Verificando código..."
	golangci-lint run

# Download dependencies
deps:
	@echo "Baixando dependências..."
	go mod download
	go mod tidy

# Unified Docker configuration
DOCKERFILE := Dockerfile
COMPOSE_FILE := docker-compose.yml

# Docker commands
docker-build:
	@echo "Construindo imagem Docker com $(DOCKERFILE)..."
	docker build -f $(DOCKERFILE) -t $(DOCKER_IMAGE) .

docker-run:
	@echo "Executando com Docker Compose ($(COMPOSE_FILE))..."
	docker-compose -f $(COMPOSE_FILE) up -d

docker-stop:
	@echo "Parando Docker Compose..."
	docker-compose -f $(COMPOSE_FILE) down

docker-logs:
	@echo "Mostrando logs do Docker..."
	docker-compose -f $(COMPOSE_FILE) logs -f kafka-consumer

docker-run-unified:
	@echo "Executando com Docker Compose unificado..."
	docker-compose -f docker-compose.yml up -d

docker-build-unified:
	@echo "Construindo imagem Docker unificada..."
	docker build -f Dockerfile -t $(DOCKER_IMAGE) .

send-test-message:
	@echo "Enviando mensagem de teste para Kafka..."
	./scripts/send-test-message.sh

list-topics:
	@echo "Listando tópicos do Kafka..."
	docker exec kafka kafka-topics --list --bootstrap-server localhost:9092

run-mock-server:
	@echo "Executando servidor de API mock localmente..."
	go run ./cmd/mock-server

build-mock-server:
	@echo "Construindo imagem Docker do servidor de API mock..."
	docker build -f Dockerfile.mock -t mock-api-server .

# Development setup
setup: deps
	@echo "Configurando ambiente de desenvolvimento..."
	@if [ ! -f .env ]; then \
		echo "Criando arquivo .env a partir do exemplo..."; \
		cp env.example .env; \
	fi

# Help
help:
	@echo "Comandos disponíveis:"
	@echo "  build          - Compila a aplicação"
	@echo "  test           - Executa testes"
	@echo "  test-coverage  - Executa testes com relatório de cobertura"
	@echo "  clean          - Limpa artefatos de build"
	@echo "  run            - Executa a aplicação localmente"
	@echo "  fmt            - Formata o código"
	@echo "  lint           - Verifica o código"
	@echo "  deps           - Baixa dependências"
	@echo "  setup          - Configura ambiente de desenvolvimento"
	@echo "  docker-build   - Constroi imagem Docker unificada"
	@echo "  docker-run     - Executa com Docker Compose unificado"
	@echo "  docker-stop    - Para Docker Compose"
	@echo "  docker-logs    - Mostra logs do Docker"
	@echo "  docker-build-unified - Constroi imagem Docker unificada"
	@echo "  docker-run-unified   - Executa Docker Compose unificado"
	@echo "  send-test-message  - Envia mensagem de teste para Kafka"
	@echo "  list-topics        - Lista tópicos do Kafka"
	@echo "  run-mock-server    - Executa servidor de API mock localmente"
	@echo "  build-mock-server  - Constroi imagem Docker do servidor de API mock"
	@echo "  help           - Mostra este help"
