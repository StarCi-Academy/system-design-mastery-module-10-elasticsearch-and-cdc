namespace Autocomplete;

// One ranked autocomplete result; serialized as {"word": ..., "frequency": ...}.
public record Suggestion(string Word, int Frequency);

// In-memory Trie: prefix lookup is O(k); the frequency lives on the word's
// terminal node, so ranking happens in one tree walk with no secondary lookup.
public sealed class Trie
{
    private sealed class Node
    {
        public readonly Dictionary<char, Node> Children = new();
        public bool IsWord;
        public int Frequency;
        public string Word = string.Empty;
    }

    private Node _root = new();

    public void Insert(string word, int frequency)
    {
        if (string.IsNullOrEmpty(word))
        {
            return;
        }

        var current = _root;
        foreach (var ch in word.ToLowerInvariant())
        {
            if (!current.Children.TryGetValue(ch, out var child))
            {
                child = new Node();
                current.Children[ch] = child;
            }

            current = child;
        }

        current.IsWord = true;
        current.Frequency += frequency;
        current.Word = word;
    }

    public List<Suggestion> Suggest(string prefix, int limit)
    {
        var results = new List<Suggestion>();
        if (string.IsNullOrEmpty(prefix))
        {
            return results;
        }

        var current = _root;
        foreach (var ch in prefix.ToLowerInvariant())
        {
            if (!current.Children.TryGetValue(ch, out var child))
            {
                return results;
            }

            current = child;
        }

        Dfs(current, results);
        return results
            .OrderByDescending(s => s.Frequency)
            .ThenBy(s => s.Word, StringComparer.Ordinal)
            .Take(limit > 0 ? limit : results.Count)
            .ToList();
    }

    private static void Dfs(Node node, List<Suggestion> results)
    {
        if (node.IsWord)
        {
            results.Add(new Suggestion(node.Word, node.Frequency));
        }

        foreach (var child in node.Children.Values)
        {
            Dfs(child, results);
        }
    }

    public List<Suggestion> CollectAll()
    {
        var output = new List<Suggestion>();
        Collect(_root, output);
        return output;
    }

    private static void Collect(Node node, List<Suggestion> output)
    {
        if (node.IsWord)
        {
            output.Add(new Suggestion(node.Word, node.Frequency));
        }

        foreach (var child in node.Children.Values)
        {
            Collect(child, output);
        }
    }
}
