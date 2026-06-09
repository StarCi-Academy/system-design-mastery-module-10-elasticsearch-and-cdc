using Elastic.Clients.Elasticsearch;
using Elastic.Clients.Elasticsearch.Aggregations;
using Elastic.Clients.Elasticsearch.Core.Search;
using Elastic.Clients.Elasticsearch.Mapping;
using Elastic.Clients.Elasticsearch.QueryDsl;
using Elastic.Transport;

var builder = WebApplication.CreateBuilder(args);

var esNode = Environment.GetEnvironmentVariable("ES_NODE") ?? "http://localhost:9200";
var indexName = Environment.GetEnvironmentVariable("ES_INDEX") ?? "products";

// Register a single ElasticsearchClient pointed at the configured node.
var settings = new ElasticsearchClientSettings(new Uri(esNode)).DefaultIndex(indexName);
var client = new ElasticsearchClient(settings);
builder.Services.AddSingleton(client);

var app = builder.Build();

// Wait for Elasticsearch, then create the index with an explicit mapping if absent.
await EnsureIndexAsync(client, indexName);

app.MapGet("/health", () => Results.Json(new { status = "ok" }));

// Index one document and wait until it is searchable.
app.MapPost("/products", async (Product p, ElasticsearchClient es) =>
{
    var res = await es.IndexAsync(p, i => i.Index(indexName).Id(p.Id).Refresh(Refresh.WaitFor));
    return Results.Json(new { id = res.Id, result = res.Result.ToString().ToLowerInvariant() }, statusCode: 201);
});

// Bulk index many documents in one request.
app.MapPost("/products/bulk", async (BulkBody body, ElasticsearchClient es) =>
{
    var res = await es.BulkAsync(b =>
    {
        b.Index(indexName).Refresh(Refresh.WaitFor);
        foreach (var p in body.Products)
        {
            b.Index(p, op => op.Id(p.Id));
        }
    });
    return Results.Json(new { took = res.Took, errors = res.Errors, count = body.Products.Count }, statusCode: 201);
});

// Full-text search with a field boost and fuzziness.
app.MapGet("/products/search", async (string q, ElasticsearchClient es, int size = 10) =>
{
    var res = await es.SearchAsync<Product>(s => s
        .Index(indexName)
        .Size(size)
        .Query(qd => qd.MultiMatch(mm => mm
            .Query(q)
            .Fields(new[] { "name^3", "description" })
            .Fuzziness(new Fuzziness("AUTO")))));

    var hits = res.Hits.Select(h => new { id = h.Id, score = h.Score, source = h.Source });
    return Results.Json(new { total = res.Total, hits });
});

// Terms aggregation counting documents per category.
app.MapGet("/products/aggregations", async (ElasticsearchClient es) =>
{
    var res = await es.SearchAsync<Product>(s => s
        .Index(indexName)
        .Size(0)
        .Aggregations(a => a.Add("by_category", agg => agg.Terms(t => t.Field("category").Size(20)))));

    var terms = res.Aggregations!.GetStringTerms("by_category");
    var buckets = terms!.Buckets.Select(b => new { key = b.Key.ToString(), doc_count = b.DocCount });
    return Results.Json(new { by_category = new { buckets } });
});

// Fetch one document by id.
app.MapGet("/products/{id}", async (string id, ElasticsearchClient es) =>
{
    var res = await es.GetAsync<Product>(id, g => g.Index(indexName));
    if (!res.Found)
    {
        return Results.Json(new { error = "not_found" }, statusCode: 404);
    }
    return Results.Json(res.Source);
});

var port = Environment.GetEnvironmentVariable("PORT") ?? "3000";
app.Run($"http://0.0.0.0:{port}");

// EnsureIndexAsync retries the ping while Elasticsearch boots, then creates the mapping.
static async Task EnsureIndexAsync(ElasticsearchClient es, string index)
{
    for (var i = 0; i < 15; i++)
    {
        var ping = await es.PingAsync();
        if (ping.IsValidResponse)
        {
            break;
        }
        await Task.Delay(2000);
    }

    var exists = await es.Indices.ExistsAsync(index);
    if (exists.Exists)
    {
        return;
    }

    await es.Indices.CreateAsync(index, c => c
        .Mappings(m => m
            .Properties(new Properties
            {
                { "name", new TextProperty { Analyzer = "standard" } },
                { "description", new TextProperty() },
                { "price", new DoubleNumberProperty() },
                { "category", new KeywordProperty() },
                { "stock", new IntegerNumberProperty() }
            })));
}

// Product is the document shape stored in the products index.
public record Product(string Id, string Name, string Description, double Price, string Category, int Stock);

// BulkBody carries the products array of the bulk endpoint.
public record BulkBody(List<Product> Products);
