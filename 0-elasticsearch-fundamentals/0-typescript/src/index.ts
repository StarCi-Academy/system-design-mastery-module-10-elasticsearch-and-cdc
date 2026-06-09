import express, { Request, Response } from "express"
import { SearchService, Product } from "./es"

const app = express()
app.use(express.json())

const service = new SearchService()

// Health check used by smoke tests and Docker.
app.get("/health", (_req: Request, res: Response) => {
    res.json({ status: "ok" })
})

// Index one product into the inverted index.
app.post("/products", async (req: Request, res: Response) => {
    const p = req.body as Product
    const result = await service.indexOne(p)
    res.status(201).json(result)
})

// Bulk index multiple products in one Bulk request.
app.post("/products/bulk", async (req: Request, res: Response) => {
    const { products } = req.body as { products: Product[] }
    const result = await service.bulkIndex(products)
    res.status(201).json(result)
})

// Full-text search with relevance ranking and fuzziness.
app.get("/products/search", async (req: Request, res: Response) => {
    const q = String(req.query.q ?? "")
    const size = req.query.size ? Number(req.query.size) : 10
    const result = await service.search(q, size)
    res.status(200).json(result)
})

// Terms aggregation counting documents per category.
app.get("/products/aggregations", async (_req: Request, res: Response) => {
    const result = await service.aggregateByCategory()
    res.status(200).json(result)
})

// Fetch one product by id.
app.get("/products/:id", async (req: Request, res: Response) => {
    const source = await service.getById(req.params.id)
    if (source === null) {
        res.status(404).json({ error: "not_found" })
        return
    }
    res.status(200).json(source)
})

const port = Number(process.env.PORT ?? 3000)

// Bootstrap: wait for Elasticsearch, create the index, then start listening.
async function bootstrap(): Promise<void> {
    await service.ping()
    await service.ensureIndex()
    app.listen(port, () => {
        // eslint-disable-next-line no-console
        console.log(`search-api listening on :${port}`)
    })
}

void bootstrap()
