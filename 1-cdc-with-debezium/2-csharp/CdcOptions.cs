namespace CdcSearchConsumer;

/// <summary>Strongly typed configuration bound from the Cdc section.</summary>
public sealed class CdcOptions
{
    public string HttpPort { get; init; } = "3000";
    public string KafkaBrokers { get; init; } = "kafka:9092";
    public string CdcTopic { get; init; } = "cdc.public.products";
    public string EsNode { get; init; } = "http://elasticsearch:9200";
    public string EsIndex { get; init; } = "products";
}

/// <summary>Shared counters exposed via the stats endpoint.</summary>
public sealed class CdcStats
{
    public long Received;
    public long Indexed;
    public long Deleted;
}
