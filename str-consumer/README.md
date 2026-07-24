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

Conecta no broker e sobe 3 consumers em goroutines: dois no group de `KAFKA_CONSUMER_GROUP` e um terceiro fixo em `str-consumer-group-2`. Cada um imprime as mensagens recebidas (partition, offset, key, value). Encerra com `Ctrl+C` (SIGINT/SIGTERM).

### Validação e DLQ

Um interceptor marca mensagens sem a palavra "teste" no valor com o header `X-Validation-Status: REJECTED`. Mensagens rejeitadas são publicadas no tópico de exceção (`KAFKA_EXCEPTION_TOPIC`) em vez de processadas, e o offset é comitado normalmente (não reprocessa em loop). O tópico de exceção é criado automaticamente no startup, se não existir.

### Variáveis de ambiente

| Variável                          | Default                | Descrição                              |
| ---------------------------------- | ----------------------- | --------------------------------------- |
| `KAFKA_BROKERS`                    | `localhost:9092`        | brokers separados por vírgula           |
| `KAFKA_TOPIC`                      | `str-topic`              | tópico consumido                        |
| `KAFKA_CONSUMER_GROUP`             | `str-consumer-group-1`  | group ID dos 2 primeiros consumers      |
| `KAFKA_EXCEPTION_TOPIC`            | `str-topic-exception`   | tópico de destino das mensagens rejeitadas (DLQ) |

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

Pra testar a DLQ, publique uma mensagem sem "teste" no valor:

```bash
curl -X POST localhost:8080/producer \
  -H 'Content-Type: application/json' \
  -d '{"key":"2","value":"sem validacao"}'
```

O consumer imprime a rejeição e o envio pra DLQ:

```
2026/07/24 16:20:35 mensagem rejeitada enviada para str-topic-exception: partition=0 offset=31
```

## Build

```bash
go build ./...
```

## Estrutura

```
cmd/consumer/main.go     entrypoint, graceful shutdown, sobe 3 consumers
internal/config          config via env vars
internal/kafka           consumer group Sarama (consumer.go), producer da DLQ (producer.go)
```
