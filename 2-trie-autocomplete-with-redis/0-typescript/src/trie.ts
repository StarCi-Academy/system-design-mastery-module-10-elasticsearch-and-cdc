// In-memory Trie: prefix lookup is O(k), the frequency lives on the word's
// terminal node, so ranking finishes in one tree walk with no secondary lookup.

export class TrieNode {
    children: Map<string, TrieNode> = new Map()
    isWord = false
    frequency = 0
    word = ""
}

export interface Suggestion {
    word: string
    frequency: number
}

export class Trie {
    private root = new TrieNode()

    insert(word: string, frequency = 1): void {
        if (!word) return
        let current = this.root
        for (const char of word.toLowerCase()) {
            if (!current.children.has(char)) {
                current.children.set(char, new TrieNode())
            }
            current = current.children.get(char)!
        }
        current.isWord = true
        current.frequency += frequency
        current.word = word
    }

    suggest(prefix: string, limit = 5): Suggestion[] {
        if (!prefix) return []
        let current = this.root
        for (const char of prefix.toLowerCase()) {
            if (!current.children.has(char)) return []
            current = current.children.get(char)!
        }
        const results: Suggestion[] = []
        this.dfs(current, results)
        return results
            .sort((a, b) => b.frequency - a.frequency || a.word.localeCompare(b.word))
            .slice(0, limit)
    }

    private dfs(node: TrieNode, results: Suggestion[]): void {
        if (node.isWord) {
            results.push({ word: node.word, frequency: node.frequency })
        }
        for (const child of node.children.values()) {
            this.dfs(child, results)
        }
    }

    // Serialize the whole tree as a flat list of (word, frequency) pairs.
    serialize(): string {
        const words: Suggestion[] = []
        this.collectAll(this.root, words)
        return JSON.stringify(words)
    }

    deserialize(payload: string): void {
        this.root = new TrieNode()
        const words: Suggestion[] = JSON.parse(payload)
        for (const entry of words) {
            this.insert(entry.word, entry.frequency)
        }
    }

    private collectAll(node: TrieNode, out: Suggestion[]): void {
        if (node.isWord) {
            out.push({ word: node.word, frequency: node.frequency })
        }
        for (const child of node.children.values()) {
            this.collectAll(child, out)
        }
    }
}
