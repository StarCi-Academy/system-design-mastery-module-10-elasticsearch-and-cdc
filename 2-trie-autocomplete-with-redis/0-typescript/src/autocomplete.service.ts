import Redis from "ioredis"
import { Trie, Suggestion } from "./trie"

const STATE_KEY = "autocomplete:trie:state"
const SEED = ["apple", "application", "app store", "app", "banana", "bandwidth"]

export class AutocompleteService {
    private trie = new Trie()
    private redis: Redis | null

    constructor(redis: Redis | null) {
        this.redis = redis
    }

    async init(): Promise<void> {
        await this.loadState()
    }

    async recordSearch(query: string): Promise<void> {
        const trimmed = query.trim()
        if (!trimmed) return
        this.trie.insert(trimmed, 1)
        await this.persistState()
    }

    suggest(prefix: string, limit = 5): Suggestion[] {
        return this.trie.suggest(prefix, limit)
    }

    private async persistState(): Promise<void> {
        if (!this.redis) return
        // Snapshot the whole Trie as JSON under one Redis key.
        await this.redis.set(STATE_KEY, this.trie.serialize())
    }

    private async loadState(): Promise<void> {
        if (!this.redis) {
            this.seedDefaults()
            return
        }
        const saved = await this.redis.get(STATE_KEY)
        if (saved) {
            this.trie.deserialize(saved)
            console.log("Trie restored from Redis")
        } else {
            this.seedDefaults()
            await this.persistState()
        }
    }

    private seedDefaults(): void {
        for (const word of SEED) {
            this.trie.insert(word, 1)
        }
    }
}
