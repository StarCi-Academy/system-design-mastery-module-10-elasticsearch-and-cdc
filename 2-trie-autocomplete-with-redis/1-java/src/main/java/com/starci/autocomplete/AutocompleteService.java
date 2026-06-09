package com.starci.autocomplete;

import com.fasterxml.jackson.core.type.TypeReference;
import com.fasterxml.jackson.databind.ObjectMapper;
import jakarta.annotation.PostConstruct;
import org.springframework.data.redis.core.StringRedisTemplate;
import org.springframework.stereotype.Service;

import java.util.List;

@Service
public class AutocompleteService {

    private static final String STATE_KEY = "autocomplete:trie:state";
    private static final List<String> SEED =
            List.of("apple", "application", "app store", "app", "banana", "bandwidth");

    private final Trie trie = new Trie();
    private final StringRedisTemplate redis;
    private final ObjectMapper mapper = new ObjectMapper();

    public AutocompleteService(StringRedisTemplate redis) {
        this.redis = redis;
    }

    @PostConstruct
    public void loadState() {
        try {
            String saved = redis.opsForValue().get(STATE_KEY);
            if (saved != null && !saved.isBlank()) {
                List<Suggestion> words = mapper.readValue(saved, new TypeReference<>() {});
                for (Suggestion w : words) {
                    trie.insert(w.word(), w.frequency());
                }
                return;
            }
        } catch (Exception ignored) {
            // Fall through to seeding on any read/parse error.
        }
        seedDefaults();
        persistState();
    }

    public void recordSearch(String query) {
        if (query == null || query.trim().isEmpty()) {
            return;
        }
        trie.insert(query.trim(), 1);
        persistState();
    }

    public List<Suggestion> suggest(String prefix, int limit) {
        return trie.suggest(prefix, limit);
    }

    private void seedDefaults() {
        for (String w : SEED) {
            trie.insert(w, 1);
        }
    }

    private void persistState() {
        try {
            // Snapshot the whole Trie as JSON under one Redis key.
            redis.opsForValue().set(STATE_KEY, mapper.writeValueAsString(trie.collectAll()));
        } catch (Exception ignored) {
            // Snapshotting is best-effort; lookups still serve from memory.
        }
    }
}
