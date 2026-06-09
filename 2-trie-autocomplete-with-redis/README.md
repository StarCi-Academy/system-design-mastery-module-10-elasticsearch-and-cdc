# 2-trie-autocomplete-with-redis

Trie autocomplete with Redis snapshot persistence, implemented in four languages that all expose the **same API contract**:

| Endpoint | Method | Status | Body / Response |
| --- | --- | --- | --- |
| `/api/autocomplete/search` | POST | `201` | `{query}` → `{success, message}` |
| `/api/autocomplete/suggest?prefix=&limit=` | GET | `200` | `{prefix, suggestions:[{word, frequency}]}` |

Each language holds an in-memory **Trie** (O(k) prefix lookup, frequency on the terminal node) and snapshots the whole tree to Redis under the single key `autocomplete:trie:state`. On startup it restores from the snapshot, or seeds a sample set (`apple`, `application`, `app store`, `app`, `banana`, `bandwidth`).

## Layout

```
0-typescript/   Express + ioredis
1-java/         Spring Boot + Spring Data Redis (Lettuce)
2-csharp/       ASP.NET Core minimal API + StackExchange.Redis
3-go/           net/http + go-redis/v9
.docker/        compose.yaml (Redis 7 + the chosen service)
```

## Run

```bash
cd .docker
docker compose up -d --build
```

`compose.yaml` builds the TypeScript service by default. Repoint `build.context` at `../1-java`, `../2-csharp`, or `../3-go` to run a different language — the contract is identical.
