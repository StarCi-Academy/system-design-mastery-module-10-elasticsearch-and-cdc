package main

import (
	"sort"
	"strings"
)

// trieNode is one character node; the frequency lives on the word's terminal node.
type trieNode struct {
	children  map[rune]*trieNode
	isWord    bool
	frequency int
	word      string
}

func newTrieNode() *trieNode {
	return &trieNode{children: make(map[rune]*trieNode)}
}

// Suggestion is one ranked autocomplete result.
type Suggestion struct {
	Word      string `json:"word"`
	Frequency int    `json:"frequency"`
}

// Trie holds the in-memory prefix tree.
type Trie struct {
	root *trieNode
}

func NewTrie() *Trie {
	return &Trie{root: newTrieNode()}
}

func (t *Trie) Insert(word string, frequency int) {
	if word == "" {
		return
	}
	current := t.root
	for _, char := range strings.ToLower(word) {
		child, ok := current.children[char]
		if !ok {
			child = newTrieNode()
			current.children[char] = child
		}
		current = child
	}
	current.isWord = true
	current.frequency += frequency
	current.word = word
}

func (t *Trie) Suggest(prefix string, limit int) []Suggestion {
	if prefix == "" {
		return []Suggestion{}
	}
	current := t.root
	for _, char := range strings.ToLower(prefix) {
		child, ok := current.children[char]
		if !ok {
			return []Suggestion{}
		}
		current = child
	}
	results := []Suggestion{}
	dfs(current, &results)
	sort.Slice(results, func(i, j int) bool {
		if results[i].Frequency != results[j].Frequency {
			return results[i].Frequency > results[j].Frequency
		}
		return results[i].Word < results[j].Word
	})
	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}
	return results
}

func dfs(node *trieNode, results *[]Suggestion) {
	if node.isWord {
		*results = append(*results, Suggestion{Word: node.word, Frequency: node.frequency})
	}
	for _, child := range node.children {
		dfs(child, results)
	}
}

// Serialize flattens the tree to a list of (word, frequency) pairs.
func (t *Trie) collectAll() []Suggestion {
	out := []Suggestion{}
	collect(t.root, &out)
	return out
}

func collect(node *trieNode, out *[]Suggestion) {
	if node.isWord {
		*out = append(*out, Suggestion{Word: node.word, Frequency: node.frequency})
	}
	for _, child := range node.children {
		collect(child, out)
	}
}
