package com.starci.cdc;

import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import java.util.Map;

/** Exposes health and stats endpoints used by the lesson testing flows. */
@RestController
@RequestMapping("/api/cdc")
public class CdcController {

    private final CdcConsumer consumer;

    public CdcController(CdcConsumer consumer) {
        this.consumer = consumer;
    }

    @GetMapping("/health")
    public Map<String, String> health() {
        return Map.of("status", "ok");
    }

    @GetMapping("/stats")
    public Map<String, Long> stats() {
        return Map.of(
                "received", consumer.getReceived(),
                "indexed", consumer.getIndexed(),
                "deleted", consumer.getDeleted());
    }
}
