package com.starci.autocomplete;

import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

import java.util.List;
import java.util.Map;

@RestController
@RequestMapping("/api/autocomplete")
public class AutocompleteController {

    private final AutocompleteService service;

    public AutocompleteController(AutocompleteService service) {
        this.service = service;
    }

    public record SearchRequest(String query) {
    }

    @PostMapping("/search")
    public ResponseEntity<Map<String, Object>> search(@RequestBody SearchRequest request) {
        String query = request == null ? null : request.query();
        if (query == null || query.trim().isEmpty()) {
            return ResponseEntity.badRequest()
                    .body(Map.of("success", false, "message", "query is required"));
        }
        service.recordSearch(query);
        return ResponseEntity.status(HttpStatus.CREATED).body(Map.of(
                "success", true,
                "message", "Recorded search for \"" + query + "\""));
    }

    @GetMapping("/suggest")
    public ResponseEntity<Map<String, Object>> suggest(
            @RequestParam String prefix,
            @RequestParam(defaultValue = "5") int limit) {
        List<Suggestion> suggestions = service.suggest(prefix, limit);
        return ResponseEntity.ok(Map.of("prefix", prefix, "suggestions", suggestions));
    }
}
