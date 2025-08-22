#!/bin/bash

echo "Enviando mensagem de teste para o Kafka..."

TEST_MESSAGE='{"ordemDeVenda":"order123","etapaAtual":"FATURADO"}'

echo "$TEST_MESSAGE" | docker exec -i kafka kafka-console-producer \
  --topic challenge-topic \
  --bootstrap-server localhost:9092

if [ $? -eq 0 ]; then
    echo "Mensagem enviada com sucesso!"
    echo "Mensagem: $TEST_MESSAGE"
    echo ""
    echo "Para ver os logs do consumer:"
    echo "   make docker-logs"
else
    echo "Erro ao enviar mensagem"
    exit 1
fi
