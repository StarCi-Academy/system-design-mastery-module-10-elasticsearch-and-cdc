package com.starci.autocomplete;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

// In-memory Trie: prefix lookup is O(k); the frequency lives on the word's
// terminal node, so ranking happens in one tree walk with no secondary lookup.
public class Trie {

    private static final class Node {
        final Map<Character, Node> children = new HashMap<>();
        boolean isWord = false;
        int frequency = 0;
        String word = "";
    }

    private Node root = new Node();

    public void insert(String word, int frequency) {
        if (word == null || word.isEmpty()) {
            return;
        }
        Node current = root;
        for (char ch : word.toLowerCase().toCharArray()) {
            current = current.children.computeIfAbsent(ch, k -> new Node());
        }
        current.isWord = true;
        current.frequency += frequency;
        current.word = word;
    }

    public List<Suggestion> suggest(String prefix, int limit) {
        List<Suggestion> results = new ArrayList<>();
        if (prefix == null || prefix.isEmpty()) {
            return results;
        }
        Node current = root;
        for (char ch : prefix.toLowerCase().toCharArray()) {
            current = current.children.get(ch);
            if (current == null) {
                return results;
            }
        }
        dfs(current, results);
        results.sort(Comparator.comparingInt(Suggestion::frequency).reversed()
                .thenComparing(Suggestion::word));
        if (limit > 0 && results.size() > limit) {
            return new ArrayList<>(results.subList(0, limit));
        }
        return results;
    }

    private void dfs(Node node, List<Suggestion> results) {
        if (node.isWord) {
            results.add(new Suggestion(node.word, node.frequency));
        }
        for (Node child : node.children.values()) {
            dfs(child, results);
        }
    }

    public List<Suggestion> collectAll() {
        List<Suggestion> out = new ArrayList<>();
        collect(root, out);
        return out;
    }

    private void collect(Node node, List<Suggestion> out) {
        if (node.isWord) {
            out.add(new Suggestion(node.word, node.frequency));
        }
        for (Node child : node.children.values()) {
            collect(child, out);
        }
    }
}
