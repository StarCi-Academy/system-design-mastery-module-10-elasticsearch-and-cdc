import { Client } from "@elastic/elasticsearch"

// Product is the document shape stored in the `products` index.
export interface Product {
    id: string
    name: string
    description: string
    price: number
    category: string
    stock: number
}

// Bootstrap reads config once here; later lessons move this into a config layer.
const node = process.env.ES_NODE ?? "http://localhost:9200"
const indexName = process.env.ES_INDEX ?? "products"

// SearchService wraps the Elasticsearch client for the `products` index.
export class SearchService {
    private readonly es: Client

    public constructor() {
        this.es = new Client({ node })
    }

    // index returns the configured index name.
    public index(): string {
        return indexName
    }

    // ping retries the Elasticsearch ping up to `attempts` times while it boots.
    public async ping(attempts = 15): Promise<void> {
        for (let i = 0; i < attempts; i++) {
            try {
                await this.es.ping()
                return
            } catch {
                await new Promise((r) => setTimeout(r, 2000))
            }
        }
        throw new Error("Elasticsearch is not reachable")
    }

    // ensureIndex creates the `products` index with an explicit mapping if absent.
    public async ensureIndex(): Promise<void> {
        const exists = await this.es.indices.exists({ index: this.index() })
        if (exists) return
        await this.es.indices.create({
            index: this.index(),
            mappings: {
                properties: {
                    name: { type: "text", analyzer: "standard" },
                    description: { type: "text" },
                    price: { type: "double" },
                    category: { type: "keyword" },
                    stock: { type: "integer" },
                },
            },
        })
    }

    // indexOne writes a single document and waits until it is searchable.
    public async indexOne(p: Product): Promise<{ id: string; result: string }> {
        const res = await this.es.index({
            index: this.index(),
            id: p.id,
            document: {
                name: p.name,
                description: p.description,
                price: p.price,
                category: p.category,
                stock: p.stock,
            },
            refresh: "wait_for",
        })
        return { id: res._id!, result: res.result }
    }

    // bulkIndex bundles many index operations into a single Bulk request.
    public async bulkIndex(products: Product[]): Promise<{ took: number; errors: boolean; count: number }> {
        const operations = products.flatMap((p) => [
            { index: { _index: this.index(), _id: p.id } },
            { name: p.name, description: p.description, price: p.price, category: p.category, stock: p.stock },
        ])
        const res = await this.es.bulk({ operations, refresh: "wait_for" })
        return { took: res.took, errors: res.errors, count: products.length }
    }

    // search runs a multi_match with a field boost and fuzziness, returning ranked hits.
    public async search(
        q: string,
        size = 10,
    ): Promise<{ total: number; hits: Array<{ id: string; score: number | null; source: unknown }> }> {
        const res = await this.es.search({
            index: this.index(),
            size,
            query: {
                multi_match: {
                    query: q,
                    fields: ["name^3", "description"],
                    fuzziness: "AUTO",
                },
            },
        })
        const total = typeof res.hits.total === "number" ? res.hits.total : (res.hits.total?.value ?? 0)
        return {
            total,
            hits: res.hits.hits.map((h) => ({ id: h._id!, score: h._score ?? null, source: h._source })),
        }
    }

    // getById fetches one document by id, or null if it does not exist.
    public async getById(id: string): Promise<unknown | null> {
        const exists = await this.es.exists({ index: this.index(), id })
        if (!exists) return null
        const res = await this.es.get({ index: this.index(), id })
        return res._source
    }

    // aggregateByCategory counts documents per category with a terms aggregation.
    public async aggregateByCategory(): Promise<unknown> {
        const res = await this.es.search({
            index: this.index(),
            size: 0,
            aggs: { by_category: { terms: { field: "category", size: 20 } } },
        })
        return res.aggregations
    }
}
