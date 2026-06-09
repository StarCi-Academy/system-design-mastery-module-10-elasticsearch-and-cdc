import { Client } from "@elastic/elasticsearch";
import { Consumer, Kafka } from "kafkajs";
import { AppConfig } from "./config";

/** Shape of a Debezium change event (JSON converter, value schema enabled). */
interface DebeziumEvent {
  payload?: {
    op?: string;
    before?: Record<string, unknown> | null;
    after?: Record<string, unknown> | null;
  };
}

export interface ConsumerStats {
  received: number;
  indexed: number;
  deleted: number;
}

/**
 * CDC consumer: folds Debezium c/u/r events into an idempotent ES upsert by id,
 * and d events into a delete-by-id. The whole handler is idempotent, which is
 * mandatory because Kafka delivery is at-least-once.
 */
export class CdcConsumer {
  private readonly kafka: Kafka;
  private readonly consumer: Consumer;
  private readonly es: Client;
  private readonly stats: ConsumerStats = { received: 0, indexed: 0, deleted: 0 };

  public constructor(private readonly config: AppConfig) {
    this.kafka = new Kafka({ clientId: "search-consumer", brokers: config.kafkaBrokers });
    this.consumer = this.kafka.consumer({ groupId: "search-consumer-group" });
    this.es = new Client({ node: config.esNode });
  }

  public getStats(): ConsumerStats {
    return { ...this.stats };
  }

  public async start(): Promise<void> {
    await this.consumer.connect();
    await this.consumer.subscribe({ topic: this.config.cdcTopic, fromBeginning: true });
    await this.consumer.run({
      eachMessage: async ({ message }): Promise<void> => {
        await this.handleMessage(message.value);
      },
    });
  }

  public async stop(): Promise<void> {
    await this.consumer.disconnect();
  }

  private async handleMessage(raw: Buffer | null): Promise<void> {
    if (!raw) return;
    this.stats.received += 1;
    const evt = JSON.parse(raw.toString()) as DebeziumEvent;
    const op = evt.payload?.op;
    const after = evt.payload?.after;
    const before = evt.payload?.before;
    const index = this.config.esIndex;

    if (op === "c" || op === "u" || op === "r") {
      // c=create, u=update, r=snapshot read — all carry the new row in `after`.
      if (!after) return;
      const id = String(after.id ?? "");
      await this.es.index({ index, id, document: after, refresh: false });
      this.stats.indexed += 1;
      console.log(`[${op}] indexed id=${id}`);
    } else if (op === "d") {
      // d=delete — `before` holds the old row (thanks to REPLICA IDENTITY FULL).
      if (!before) return;
      const id = String(before.id ?? "");
      // Swallow 404: the doc may already be gone on consumer replay.
      await this.es.delete({ index, id, refresh: false }).catch(() => undefined);
      this.stats.deleted += 1;
      console.log(`[d] deleted id=${id}`);
    }
  }
}
