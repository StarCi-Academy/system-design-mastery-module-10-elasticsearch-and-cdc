using CdcSearchConsumer;

var builder = WebApplication.CreateBuilder(args);

var options = builder.Configuration.GetSection("Cdc").Get<CdcOptions>() ?? new CdcOptions();
builder.Services.AddSingleton(options);
builder.Services.AddSingleton<CdcStats>();
builder.Services.AddHostedService<CdcConsumerService>();

// Bind Kestrel to the configured HTTP port.
builder.WebHost.UseUrls($"http://0.0.0.0:{options.HttpPort}");

var app = builder.Build();

app.MapGet("/api/cdc/health", () => Results.Json(new { status = "ok" }));
app.MapGet("/api/cdc/stats", (CdcStats stats) => Results.Json(new
{
    received = Interlocked.Read(ref stats.Received),
    indexed = Interlocked.Read(ref stats.Indexed),
    deleted = Interlocked.Read(ref stats.Deleted),
}));

app.Run();
