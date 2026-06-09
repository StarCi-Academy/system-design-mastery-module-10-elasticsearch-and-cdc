/**
 * Centralised configuration read once at bootstrap. Mirrors the lesson's
 * ConfigModule pattern: env vars are defined in compose.yaml; nothing else
 * in the codebase reads process.env directly.
 */
export interface AppConfig {
  readonly httpPort: number;
  readonly kafkaBrokers: string[];
  readonly cdcTopic: string;
  readonly esNode: string;
  readonly esIndex: string;
}

export function loadConfig(): AppConfig {
  return {
    httpPort: Number(process.env.HTTP_PORT ?? "3000"),
    kafkaBrokers: (process.env.KAFKA_BROKERS ?? "kafka:9092").split(","),
    cdcTopic: process.env.CDC_TOPIC ?? "cdc.public.products",
    esNode: process.env.ES_NODE ?? "http://elasticsearch:9200",
    esIndex: process.env.ES_INDEX ?? "products",
  };
}
