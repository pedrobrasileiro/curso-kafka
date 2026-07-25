# str-producer

REST API em Go (Gin) que publica mensagens no Kafka via Sarama.

## Pré-requisitos

- Go 1.26+
- Podman (ou Docker) com `podman compose` / `docker compose`

## Subir a infra (Kafka)

Compose está na raiz do repo (`../docker-compose.yml`), sobe Zookeeper, Kafka e Kafdrop.

```bash
podman compose -f ../docker-compose.yml up -d
```

Kafka fica em `localhost:9092`. Kafdrop (UI pra ver tópicos/mensagens) em [http://localhost:19000](http://localhost:19000).

## Rodar a API

```bash
go run ./cmd/api
```

Sobe em `localhost:8080` por padrão.

### Variáveis de ambiente

| Variável                 | Default          | Descrição                                                                 |
| ------------------------ | ---------------- | ------------------------------------------------------------------------- |
| `KAFKA_BROKERS`          | `localhost:9092` | brokers separados por vírgula                                             |
| `KAFKA_TOPIC`            | `str-topic`      | tópico onde as mensagens são publicadas                                   |
| `KAFKA_TOPIC_PARTITIONS` | `2`              | nº de partições, usado só na criação do tópico (se ele ainda não existir) |
| `HTTP_PORT`              | `8080`           | porta HTTP da API                                                         |

O tópico é criado automaticamente no startup da API (via `ClusterAdmin`) com o nº de partições configurado, caso ainda não exista. Se já existir, o startup segue normal — as partições não são alteradas.

## Endpoints

- `GET /healthz` — liveness, sempre 200 se o processo está de pé.
- `GET /readyz` — 200 se conseguir falar com o broker Kafka, 503 caso contrário.
- `POST /producer` — publica mensagem no tópico configurado.

  ```bash
  curl -X POST localhost:8080/producer \
    -H 'Content-Type: application/json' \
    -d '{"key":"1","value":"teste"}'
  ```

  Resposta (202):

  ```json
  { "partition": 0, "offset": 0 }
  ```

## Build

```bash
go build ./...
```

## Estrutura

```
cmd/api/main.go          entrypoint, graceful shutdown
internal/config          config via env vars
internal/kafka           wrapper do producer Sarama
internal/handler         handlers HTTP (Gin)
internal/router          registro de rotas
```
