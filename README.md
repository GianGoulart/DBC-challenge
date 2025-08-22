# Kafka Consumer Microservice

Este é um microserviço que atua como consumidor de mensagens do Kafka, processando payloads e encaminhando-os para outro microserviço via REST API.

## Descrição

O microserviço é responsável por:
1. Consumir mensagens de um tópico específico do Kafka
2. Processar o payload recebido (formato definido em `payload.json`)
3. Encaminhar o payload para outro microserviço via REST API (método PATCH)

## Pré-requisitos

- Go 1.24.1 ou superior
- Apache Kafka v3.6
- Docker (opcional, para ambiente de desenvolvimento)

## Estrutura do Projeto

```
.
├── README.md
├── go.mod
├── go.sum
├── main.go
├── internal/
│   ├── consumer/
│   │   └── kafka.go
│   ├── service/
│   │   └── processor.go
│   └── config/
│       └── config.go
└── .env
```

## Configuração

1. Configure as variáveis de ambiente
Crie um arquivo `.env` na raiz do projeto com as seguintes variáveis:
```env
KAFKA_BOOTSTRAP_SERVERS=localhost:9092
KAFKA_USERNAME=exemplo
KAFKA_PASSWORD=exemplo
KAFKA_SASL_MECHANISM=SCRAM-SHA-256
KAFKA_SECURITY_PROTOCOL="SASL_PLAINTEXT"
KAFKA_GROUP_ID=seu-grupo
KAFKA_TOPIC=seu-topico
KAFKA_TOPIC_DLQ=seu-topico-dlq
TARGET_SERVICE_URL=http://localhost:8080/api/v1
```

## Como Executar

Avaliaremos o código com nossos sistemas

1. Crie um ambiente em docker com Kafka v3.6 para realizar seu desenvolvimento e testes.

## Dependências Principais

- github.com/confluentinc/confluent-kafka-go/v2
- github.com/spf13/viper (para gerenciamento de variáveis de ambiente)

## Formato do Payload

O payload esperado segue o formato definido em `payload.json`. O mesmo payload será encaminhado para o serviço destino via método PATCH.

## Logs

O serviço registra logs para:
- Conexão com o Kafka
- Recebimento de mensagens
- Processamento do payload
- Chamadas ao serviço destino
- Erros durante o processamento

## Contribuição

1. Faça um repositório no seu GitHub para ser compartilhado com o time.


## Como Executar

# 1. Construir a imagem do consumer
docker build -f Dockerfile.mac -t kafka-consumer-microservice .

# 2. Construir a imagem do mock server
docker build -f Dockerfile.mock -t mock-api-server .

# 3. Executar o ambiente completo
docker-compose -f docker-compose.mac.yml up -d

# 4. Verificar se tudo está funcionando
docker-compose -f docker-compose.mac.yml ps

# 5. Ver logs do consumer
docker-compose -f docker-compose.mac.yml logs kafka-consumer

# 6. Enviar mensagem de teste
echo '{"ordemDeVenda":"order123","etapaAtual":"FATURADO"}' | docker exec -i kafka kafka-console-producer --topic challenge-topic --bootstrap-server localhost:9092

# 7. Parar o ambiente
docker-compose -f docker-compose.mac.yml down
```

#### Para Linux:

# 1. Construir a imagem do consumer
docker build -f Dockerfile.linux -t kafka-consumer-microservice .

# 2. Construir a imagem do mock server
docker build -f Dockerfile.mock -t mock-api-server .

# 3. Executar o ambiente completo
docker-compose -f docker-compose.linux.yml up -d

# 4. Verificar se tudo está funcionando
docker-compose -f docker-compose.linux.yml ps

# 5. Ver logs do consumer
docker-compose -f docker-compose.linux.yml logs kafka-consumer

# 6. Enviar mensagem de teste
echo '{"ordemDeVenda":"order123","etapaAtual":"FATURADO"}' | docker exec -i kafka kafka-console-producer --topic challenge-topic --bootstrap-server localhost:9092

# 7. Parar o ambiente
docker-compose -f docker-compose.linux.yml down
```

#### Estrutura Adicionais:

- zookeeper: Gerenciamento de configuração do Kafka
- kafka-topics: Criação automática dos tópicos
- mock-api: Servidor mock para simular a API externa

#### Observações Pessoais

Deixei tambem configurado com a ajuda de IA um makefile para ajudar na inicialização do projeto e rodar testes de forma mais simples

Deixo tambem um script para test de envio de mensagens localizado /scripts/send-test-message.sh

Foi criado tambem um Dockerfile.mock para simular uma api externa que ira receber essa mensagem que foi consumida