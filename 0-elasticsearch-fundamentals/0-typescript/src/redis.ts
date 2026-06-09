import Redis from "ioredis"

// Redis is the cache layer that fronts hot search queries in production.
// In this lab it is wired but the search flow goes straight to Elasticsearch.
const host = process.env.REDIS_HOST ?? "localhost"
const port = Number(process.env.REDIS_PORT ?? 6379)

export const redis = new Redis({ host, port, lazyConnect: true })
