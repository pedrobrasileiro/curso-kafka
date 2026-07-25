# payment-consumer

Serviço em Go que consome o Kafka (`payment-topic`, publicado pelo `payment-service`) e imprime no console o objeto de pagamento recebido.

## Arquitetura

Clean Architecture + SOLID:

```
domain/entities          -> entidades de domínio (PaymentEntity)
domain/repositories       -> interfaces de repositório (Payment)
domain/usecases           -> regras de aplicação (ReceivePaymentUsecase)
infra/repositories         -> implementação do repositório, depende só de datasource
infra/datasources          -> interface + implementação concreta (ConsolePaymentDatasource)
internal/kafka              -> client Kafka (sarama, consumer group)
internal/config               -> variáveis de ambiente
cmd/consumer                    -> composition root (uber-go/fx)
```

Injeção de dependência via [uber-go/fx](https://github.com/uber-go/fx).

## Variáveis de ambiente

| Variável                     | Default                  |
|-------------------------------|---------------------------|
| `KAFKA_BROKERS`                | `localhost:9092`          |
| `KAFKA_TOPIC`                    | `payment-topic`           |
| `KAFKA_CONSUMER_GROUP`            | `payment-consumer-group`  |
| `KAFKA_EMAIL_CONSUMER_GROUP`        | `email-group`              |

## Rodando

```bash
go run ./cmd/consumer
```

Sobe 2 consumer groups em paralelo, ambos consumindo `KAFKA_TOPIC`: `KAFKA_CONSUMER_GROUP` e `KAFKA_EMAIL_CONSUMER_GROUP`. Cada mensagem recebida é impressa no console.

## Docker

Build multi-stage (compila em `golang:alpine`, roda em `alpine`):

```bash
podman build -t pedrobrasileiro/payment-consumer:1.0.0 .
```

Rodar:

```bash
podman run pedrobrasileiro/payment-consumer:1.0.0
```
