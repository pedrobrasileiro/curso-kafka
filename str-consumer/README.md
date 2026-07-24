# str-consumer

Consumer em Go que lê mensagens do Kafka via Sarama e imprime no console.

## Pré-requisitos

- Go 1.26+
- Podman (ou Docker) com `podman compose` / `docker compose`

## Subir a infra (Kafka)

Compose está na raiz do repo (`../docker-compose.yml`), sobe Zookeeper, Kafka e Kafdrop.

```bash
podman compose -f ../docker-compose.yml up -d
```

Kafka fica em `localhost:9092`. Kafdrop (UI pra ver tópicos/mensagens) em [http://localhost:19000](http://localhost:19000).

## Rodar o consumer

```bash
go run ./cmd/consumer
```

Conecta no broker, entra no consumer group e imprime cada mensagem recebida (partition, offset, key, value). Encerra com `Ctrl+C` (SIGINT/SIGTERM).

### Variáveis de ambiente

| Variável               | Default              | Descrição                              |
| ----------------------- | -------------------- | --------------------------------------- |
| `KAFKA_BROKERS`         | `localhost:9092`     | brokers separados por vírgula           |
| `KAFKA_TOPIC`           | `str-topic`          | tópico consumido                        |
| `KAFKA_CONSUMER_GROUP`  | `str-consumer-group` | group ID do consumer                    |

Consome desde o offset mais antigo (`OffsetOldest`) quando não há offset salvo pro group.

## Testando ponta a ponta

Com o consumer rodando, publique uma mensagem pelo [str-producer](../str-producer):

```bash
cd ../str-producer && go run ./cmd/api
# em outro terminal
curl -X POST localhost:8080/producer \
  -H 'Content-Type: application/json' \
  -d '{"key":"1","value":"teste"}'
```

O consumer deve imprimir algo como:

```
2026/07/24 11:17:39 mensagem recebida: partition=1 offset=0 key=1 value=teste
```

## Build

```bash
go build ./...
```

## Estrutura

```
cmd/consumer/main.go     entrypoint, graceful shutdown
internal/config          config via env vars
internal/kafka           consumer group Sarama, imprime mensagens no console
```
