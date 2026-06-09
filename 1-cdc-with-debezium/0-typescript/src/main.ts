import { createServer } from "http";
import { loadConfig } from "./config";
import { CdcConsumer } from "./consumer";

/**
 * Bootstrap: start the CDC consumer and a tiny HTTP server exposing
 * GET /api/cdc/health and GET /api/cdc/stats for the lesson testing flows.
 */
async function bootstrap(): Promise<void> {
  const config = loadConfig();
  const consumer = new CdcConsumer(config);

  const server = createServer((req, res): void => {
    if (req.url === "/api/cdc/health") {
      res.writeHead(200, { "content-type": "application/json" });
      res.end(JSON.stringify({ status: "ok" }));
      return;
    }
    if (req.url === "/api/cdc/stats") {
      res.writeHead(200, { "content-type": "application/json" });
      res.end(JSON.stringify(consumer.getStats()));
      return;
    }
    res.writeHead(404, { "content-type": "application/json" });
    res.end(JSON.stringify({ error: "not found" }));
  });

  server.listen(config.httpPort, (): void => {
    console.log(`search-consumer http listening on :${config.httpPort}`);
  });

  // Retry the Kafka connection until the broker is reachable (cold start race).
  for (;;) {
    try {
      await consumer.start();
      console.log(`search-consumer subscribed to ${config.cdcTopic}`);
      break;
    } catch (err) {
      console.error(`kafka not ready, retrying in 3s: ${(err as Error).message}`);
      await new Promise((resolve) => setTimeout(resolve, 3000));
    }
  }
}

bootstrap().catch((err): void => {
  console.error(err);
  process.exit(1);
});
