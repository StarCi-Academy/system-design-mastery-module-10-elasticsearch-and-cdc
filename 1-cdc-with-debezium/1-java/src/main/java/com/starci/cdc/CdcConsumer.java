package com.starci.cdc;

import co.elastic.clients.elasticsearch.ElasticsearchClient;
import com.fasterxml.jackson.databind.JsonNode;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.kafka.annotation.KafkaListener;
import org.springframework.stereotype.Component;

import java.io.StringReader;
import java.util.concurrent.atomic.AtomicLong;

/**
 * CDC consumer: folds Debezium c/u/r events into an idempotent ES upsert by id,
 * and d events into a delete-by-id. The handler is idempotent, which is
 * mandatory because Kafka delivery is at-least-once.
 */
@Component
public class CdcConsumer {

    private final ElasticsearchClient es;
    private final ObjectMapper mapper = new ObjectMapper();
    private final String index;

    private final AtomicLong received = new AtomicLong();
    private final AtomicLong indexed = new AtomicLong();
    private final AtomicLong deleted = new AtomicLong();

    public CdcConsumer(ElasticsearchClient es, @Value("${cdc.es-index}") String index) {
        this.es = es;
        this.index = index;
    }

    public long getReceived() { return received.get(); }
    public long getIndexed() { return indexed.get(); }
    public long getDeleted() { return deleted.get(); }

    @KafkaListener(topics = "${cdc.topic}", groupId = "search-consumer-group")
    public void onMessage(String raw) throws Exception {
        if (raw == null || raw.isEmpty()) {
            return;
        }
        received.incrementAndGet();
        JsonNode payload = mapper.readTree(raw).path("payload");
        String op = payload.path("op").asText("");
        JsonNode after = payload.path("after");
        JsonNode before = payload.path("before");

        if (op.equals("c") || op.equals("u") || op.equals("r")) {
            // c=create, u=update, r=snapshot read — all carry the new row in `after`.
            if (after.isMissingNode() || after.isNull()) {
                return;
            }
            String id = after.path("id").asText();
            // Serialize outside the lambda to avoid checked exception inside the lambda.
            String afterJson = mapper.writeValueAsString(after);
            es.index(i -> i.index(index).id(id).withJson(new StringReader(afterJson)));
            indexed.incrementAndGet();
            System.out.printf("[%s] indexed id=%s%n", op, id);
        } else if (op.equals("d")) {
            // d=delete — `before` holds the old row (thanks to REPLICA IDENTITY FULL).
            if (before.isMissingNode() || before.isNull()) {
                return;
            }
            String id = before.path("id").asText();
            try {
                es.delete(d -> d.index(index).id(id));
            } catch (Exception ignored) {
                // Swallow 404: the doc may already be gone on consumer replay.
            }
            deleted.incrementAndGet();
            System.out.printf("[d] deleted id=%s%n", id);
        }
    }
}
