using System.Text.Json;
using StackExchange.Redis;

namespace Autocomplete;

// Holds the in-memory Trie and snapshots it to Redis under a single key.
public sealed class AutocompleteService
{
    private const string StateKey = "autocomplete:trie:state";
    private static readonly string[] Seed =
        { "apple", "application", "app store", "app", "banana", "bandwidth" };

    private static readonly JsonSerializerOptions JsonOpts =
        new() { PropertyNamingPolicy = JsonNamingPolicy.CamelCase, PropertyNameCaseInsensitive = true };

    private readonly Trie _trie = new();
    private readonly IDatabase _db;

    public AutocompleteService(IConnectionMultiplexer redis)
    {
        _db = redis.GetDatabase();
        LoadState();
    }

    private void LoadState()
    {
        try
        {
            var saved = _db.StringGet(StateKey);
            if (saved.HasValue)
            {
                var words = JsonSerializer.Deserialize<List<Suggestion>>(saved!, JsonOpts);
                if (words is not null)
                {
                    foreach (var word in words)
                    {
                        _trie.Insert(word.Word, word.Frequency);
                    }

                    return;
                }
            }
        }
        catch
        {
            // Fall through to seeding on any read/parse error.
        }

        SeedDefaults();
        PersistState();
    }

    public void RecordSearch(string query)
    {
        var trimmed = query.Trim();
        if (trimmed.Length == 0)
        {
            return;
        }

        _trie.Insert(trimmed, 1);
        PersistState();
    }

    public List<Suggestion> Suggest(string prefix, int limit) => _trie.Suggest(prefix, limit);

    private void SeedDefaults()
    {
        foreach (var word in Seed)
        {
            _trie.Insert(word, 1);
        }
    }

    private void PersistState()
    {
        // Snapshot the whole Trie as JSON under one Redis key.
        _db.StringSet(StateKey, JsonSerializer.Serialize(_trie.CollectAll(), JsonOpts));
    }
}
