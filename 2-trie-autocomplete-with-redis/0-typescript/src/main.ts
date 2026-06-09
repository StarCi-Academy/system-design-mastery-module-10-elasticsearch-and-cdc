import express, { Request, Response } from "express"
import Redis from "ioredis"
import { AutocompleteService } from "./autocomplete.service"

async function bootstrap(): Promise<void> {
    const port = parseInt(process.env.APP_PORT || "3000", 10)
    const redisHost = process.env.REDIS_HOST || "127.0.0.1"
    const redisPort = parseInt(process.env.REDIS_PORT || "6379", 10)

    const redis = new Redis({ host: redisHost, port: redisPort, lazyConnect: false })
    const service = new AutocompleteService(redis)
    await service.init()

    const app = express()
    app.use(express.json())

    app.post("/api/autocomplete/search", async (req: Request, res: Response) => {
        const query = (req.body && req.body.query) || ""
        if (!query || !String(query).trim()) {
            return res.status(400).json({ success: false, message: "query is required" })
        }
        await service.recordSearch(String(query))
        return res.status(201).json({
            success: true,
            message: `Recorded search for "${String(query)}"`,
        })
    })

    app.get("/api/autocomplete/suggest", (req: Request, res: Response) => {
        const prefix = String(req.query.prefix || "")
        const limit = parseInt(String(req.query.limit || "5"), 10)
        const suggestions = service.suggest(prefix, limit)
        return res.status(200).json({ prefix, suggestions })
    })

    app.listen(port, () => {
        console.log(`autocomplete-service listening on :${port}`)
    })
}

bootstrap().catch((err) => {
    console.error(err)
    process.exit(1)
})
