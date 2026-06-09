using System.Text.Json;
using Confluent.Kafka;
using Elastic.Clients.Elasticsearch;

namespace CdcSearchConsumer;

/// <summary>
/// Background consumer: folds Debezium c/u/r events into an idempotent ES upsert
/// by id and d events into a delete-by-id. The handler is idempotent because
/// Kafka delivery is at-least-once.
/// </summary>
public sealed class CdcConsumerService : BackgroundService
{
    private readonly CdcOptions _options;
    private readonly CdcStats _stats;
    private readonly ElasticsearchClient _es;
    private readonly ILogger<CdcConsumerService> _logger;

    public CdcConsumerService(CdcOptions options, CdcStats stats, ILogger<CdcConsumerService> logger)
    {
        _options = options;
        _stats = stats;
        _logger = logger;
        _es = new ElasticsearchClient(new Uri(options.EsNode));
    }

    protected override async Task ExecuteAsync(CancellationToken stoppingToken)
    {
        var config = new ConsumerConfig
        {
            BootstrapServers = _options.KafkaBrokers,
            GroupId = "search-consumer-group",
            AutoOffsetReset = AutoOffsetReset.Earliest,
            EnableAutoCommit = false,
        };

        using var consumer = new ConsumerBuilder<Ignore, string>(config).Build();
        consumer.Subscribe(_options.CdcTopic);
        _logger.LogInformation("search-consumer subscribed to {Topic}", _options.CdcTopic);

        await Task.Yield();
        while (!stoppingToken.IsCancellationRequested)
        {
            try
            {
                var result = consumer.Consume(stoppingToken);
                await HandleMessageAsync(result.Message.Value);
                consumer.Commit(result);
            }
            catch (OperationCanceledException)
            {
                break;
            }
            catch (Exception ex)
            {
                _logger.LogError(ex, "consume error");
            }
        }
    }

    private async Task HandleMessageAsync(string? raw)
    {
        if (string.IsNullOrEmpty(raw))
        {
            return;
        }

        Interlocked.Increment(ref _stats.Received);
        using var doc = JsonDocument.Parse(raw);
        var payload = doc.RootElement.GetProperty("payload");
        var op = payload.TryGetProperty("op", out var opEl) ? opEl.GetString() : null;

        if (op is "c" or "u" or "r")
        {
            // c=create, u=update, r=snapshot read — all carry the new row in `after`.
            if (!payload.TryGetProperty("after", out var after) || after.ValueKind == JsonValueKind.Null)
            {
                return;
            }

            var id = after.GetProperty("id").ToString();
            await _es.IndexAsync(after, i => i.Index(_options.EsIndex).Id(id));
            Interlocked.Increment(ref _stats.Indexed);
            _logger.LogInformation("[{Op}] indexed id={Id}", op, id);
        }
        else if (op == "d")
        {
            // d=delete — `before` holds the old row (thanks to REPLICA IDENTITY FULL).
            if (!payload.TryGetProperty("before", out var before) || before.ValueKind == JsonValueKind.Null)
            {
                return;
            }

            var id = before.GetProperty("id").ToString();
            // Swallow errors: the doc may already be gone on consumer replay.
            try
            {
                await _es.DeleteAsync(_options.EsIndex, id);
            }
            catch
            {
                // ignored
            }

            Interlocked.Increment(ref _stats.Deleted);
            _logger.LogInformation("[d] deleted id={Id}", id);
        }
    }
}
