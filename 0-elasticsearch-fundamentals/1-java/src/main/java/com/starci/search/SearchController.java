package com.starci.search;

import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.Map;

// SearchController exposes the shared REST contract for the products index.
@RestController
public class SearchController {

    private final SearchService service;

    public SearchController(SearchService service) {
        this.service = service;
    }

    @GetMapping("/health")
    public Map<String, String> health() {
        return Map.of("status", "ok");
    }

    @PostMapping("/products")
    public ResponseEntity<Map<String, Object>> index(@RequestBody Product p) throws Exception {
        return ResponseEntity.status(HttpStatus.CREATED).body(service.indexOne(p));
    }

    @PostMapping("/products/bulk")
    public ResponseEntity<Map<String, Object>> bulk(@RequestBody BulkRequest req) throws Exception {
        return ResponseEntity.status(HttpStatus.CREATED).body(service.bulkIndex(req.products()));
    }

    @GetMapping("/products/search")
    public Map<String, Object> search(@RequestParam String q,
                                      @RequestParam(defaultValue = "10") int size) throws Exception {
        return service.search(q, size);
    }

    @GetMapping("/products/aggregations")
    public Map<String, Object> aggregations() throws Exception {
        return service.aggregateByCategory();
    }

    @GetMapping("/products/{id}")
    public ResponseEntity<Object> getById(@PathVariable String id) throws Exception {
        Object source = service.getById(id);
        if (source == null) {
            return ResponseEntity.status(HttpStatus.NOT_FOUND).body(Map.of("error", "not_found"));
        }
        return ResponseEntity.ok(source);
    }

    // BulkRequest carries the products array of the bulk endpoint.
    public record BulkRequest(List<Product> products) {
    }
}
