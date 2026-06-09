using System.Text.Json;
using Autocomplete;
using StackExchange.Redis;

var builder = WebApplication.CreateBuilder(args);

var appPort = Environment.GetEnvironmentVariable("APP_PORT") ?? "3000";
var redisHost = Environment.GetEnvironmentVariable("REDIS_HOST") ?? "127.0.0.1";
var redisPort = Environment.GetEnvironmentVariable("REDIS_PORT") ?? "6379";

builder.WebHost.UseUrls($"http://0.0.0.0:{appPort}");

builder.Services.Configure<Microsoft.AspNetCore.Http.Json.JsonOptions>(o =>
    o.SerializerOptions.PropertyNamingPolicy = JsonNamingPolicy.CamelCase);

builder.Services.AddSingleton<IConnectionMultiplexer>(
    ConnectionMultiplexer.Connect($"{redisHost}:{redisPort}"));
builder.Services.AddSingleton<AutocompleteService>();

var app = builder.Build();

// Build the service eagerly so the Redis snapshot loads at startup.
var service = app.Services.GetRequiredService<AutocompleteService>();

app.MapPost("/api/autocomplete/search", (SearchRequest body) =>
{
    if (string.IsNullOrWhiteSpace(body.Query))
    {
        return Results.BadRequest(new { success = false, message = "query is required" });
    }

    service.RecordSearch(body.Query);
    return Results.Json(
        new { success = true, message = $"Recorded search for \"{body.Query}\"" },
        statusCode: StatusCodes.Status201Created);
});

app.MapGet("/api/autocomplete/suggest", (string prefix, int limit = 5) =>
    Results.Ok(new { prefix, suggestions = service.Suggest(prefix, limit) }));

app.Run();

public record SearchRequest(string Query);
