# payment-service

Serviço em Go que recebe requisições de pagamento via HTTP e publica no Kafka.

## Arquitetura

Clean Architecture + SOLID:

```
presentation/dto        -> DTOs de entrada (REST hoje, plugável pra GraphQL depois)
presentation/rest        -> controllers HTTP (PaymentHandler)
domain/entities          -> entidades de domínio (PaymentEntity)
domain/repositories       -> interfaces de repositório (Payment)
domain/usecases           -> regras de aplicação (PayUsecase)
infra/repositories         -> implementação do repositório, depende só de datasource
infra/datasources          -> interface + implementação concreta (KafkaPaymentDatasource)
internal/kafka              -> client Kafka (sarama)
internal/router               -> rotas HTTP (gin)
internal/config                -> variáveis de ambiente
cmd/api                          -> composition root (uber-go/fx)
```

Injeção de dependência via [uber-go/fx](https://github.com/uber-go/fx).

## Variáveis de ambiente

| Variável                | Default           |
|--------------------------|-------------------|
| `KAFKA_BROKERS`           | `localhost:9092`  |
| `KAFKA_TOPIC`              | `payment-topic`   |
| `KAFKA_TOPIC_PARTITIONS`    | `2`               |
| `HTTP_PORT`                  | `8080`            |

## Rodando

```bash
go run ./cmd/api
```

## Endpoints

- `GET /healthz` — liveness.
- `GET /readyz` — readiness (checa conexão com Kafka).
- `POST /payment` — enfileira um pagamento no Kafka.

### Exemplo: enfileirar pagamento

```bash
curl -X POST http://localhost:8080/payment \
  -H 'Content-Type: application/json' \
  -d '{
    "id": 1,
    "idUser": 2,
    "idProduto": 3,
    "cardNumber": "4111111111111111"
  }'
```

Resposta esperada: `202 Accepted`.

## Docker

Build multi-stage (compila em `golang:alpine`, roda em `alpine`):

```bash
podman build -t pedrobrasileiro/payment-service:1.0.0 .
```

Rodar:

```bash
podman run -p 8080:8080 pedrobrasileiro/payment-service:1.0.0
```
