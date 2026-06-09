# 1-cdc-with-debezium

Change Data Capture pipeline: **Postgres (logical WAL) → Debezium → Kafka (KRaft) → Elasticsearch**, with an idempotent search-consumer. The consumer is implemented in four languages that share the same Debezium event contract; only the consumer stack differs per language.

```
1-cdc-with-debezium/
├── .docker/                 # shared infra: compose.yaml (5 services), register-debezium.json, es-mapping.json, init.sql
├── 0-typescript/            # KafkaJS + @elastic/elasticsearch + multi-stage Dockerfile
├── 1-java/                  # Spring Boot + spring-kafka + elasticsearch-java
├── 2-csharp/                # ASP.NET Core BackgroundService + Confluent.Kafka + Elastic.Clients
└── 3-go/                    # segmentio/kafka-go + go-elasticsearch/v8
```

## Run

```bash
cd .docker
docker compose up -d --build
```

The `search-consumer` service builds from `0-typescript` by default. To run another language, repoint `search-consumer.build.context` in `compose.yaml` to `../1-java`, `../2-csharp`, or `../3-go` — the API contract and behavior are identical.

## Flows

1. Register the connector: `POST http://localhost:8083/connectors` with `.docker/register-debezium.json` (→ 201, `RUNNING`).
2. Snapshot: the 5 seed rows from `init.sql` are indexed into the ES `products` index (op `r`).
3. `INSERT` / `UPDATE` / `DELETE` directly on Postgres → Elasticsearch syncs within seconds, no dual-write.

```bash
docker compose down -v
```
