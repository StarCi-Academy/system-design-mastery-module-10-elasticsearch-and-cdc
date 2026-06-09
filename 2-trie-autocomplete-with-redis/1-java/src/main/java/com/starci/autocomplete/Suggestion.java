package com.starci.autocomplete;

// One ranked autocomplete result; serialized as {"word": ..., "frequency": ...}.
public record Suggestion(String word, int frequency) {
}
