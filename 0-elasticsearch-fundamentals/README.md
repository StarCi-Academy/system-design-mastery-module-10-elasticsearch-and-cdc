# 0-elasticsearch-fundamentals

Elasticsearch fundamentals: CRUD, full-text search, and aggregations. Four language
implementations share the same HTTP contract over an Elasticsearch 8 single-node cluster
plus a Redis cache layer.

## Languages

| Folder | Stack |
| --- | --- |
| `0-typescript` | Express + `@elastic/elasticsearch` + `ioredis` |
| `1-java` | Spring Boot + `co.elastic.clients:elasticsearch-java` |
| `2-csharp` | ASP.NET Core minimal API + `Elastic.Clients.Elasticsearch` |
| `3-go` | `net/http` + `go-elasticsearch/v8` |

## Shared API contract

| Method | Path | Response |
| --- | --- | --- |
| GET | `/health` | `200 {status:"ok"}` |
| POST | `/products` | `201 {id, result}` |
| POST | `/products/bulk` | `201 {took, errors, count}` |
| GET | `/products/search?q=` | `200 {total, hits:[{id, score, source}]}` |
| GET | `/products/aggregations` | `200 {by_category:{buckets:[{key, doc_count}]}}` |
| GET | `/products/:id` | `200 <source>` or `404 {error:"not_found"}` |

## Run (TypeScript is the canonical compose at the lesson root)

```bash
cd .docker
docker compose up -d --build
# smoke test
curl -s http://localhost:3000/health
```

Each language also ships its own `<lang>/.docker/compose.yaml`. Tear down with
`docker compose down -v`.
