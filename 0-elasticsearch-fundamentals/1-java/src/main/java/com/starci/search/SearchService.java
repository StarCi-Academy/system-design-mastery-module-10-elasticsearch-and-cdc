package com.starci.search;

import co.elastic.clients.elasticsearch.ElasticsearchClient;
import co.elastic.clients.elasticsearch._types.Refresh;
import co.elastic.clients.elasticsearch._types.mapping.Property;
import co.elastic.clients.elasticsearch._types.mapping.TypeMapping;
import co.elastic.clients.elasticsearch.core.BulkResponse;
import co.elastic.clients.elasticsearch.core.IndexResponse;
import co.elastic.clients.elasticsearch.core.SearchResponse;
import co.elastic.clients.elasticsearch.core.bulk.BulkOperation;
import co.elastic.clients.elasticsearch.core.bulk.IndexOperation;
import co.elastic.clients.elasticsearch.core.search.Hit;
import jakarta.annotation.PostConstruct;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.stereotype.Service;

import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

// SearchService wraps the typed Elasticsearch client for the products index.
@Service
public class SearchService {

    private final ElasticsearchClient es;
    private final String index;

    public SearchService(ElasticsearchClient es, @Value("${es.index:products}") String index) {
        this.es = es;
        this.index = index;
    }

    // ensureIndex creates the products index with an explicit mapping if absent.
    @PostConstruct
    public void ensureIndex() throws Exception {
        boolean exists = es.indices().exists(e -> e.index(index)).value();
        if (exists) {
            return;
        }
        es.indices().create(c -> c
                .index(index)
                .mappings(TypeMapping.of(m -> m
                        .properties("name", Property.of(p -> p.text(t -> t.analyzer("standard"))))
                        .properties("description", Property.of(p -> p.text(t -> t)))
                        .properties("price", Property.of(p -> p.double_(d -> d)))
                        .properties("category", Property.of(p -> p.keyword(k -> k)))
                        .properties("stock", Property.of(p -> p.integer(i -> i)))
                )));
    }

    // indexOne writes a single document and waits until it is searchable.
    public Map<String, Object> indexOne(Product p) throws Exception {
        IndexResponse res = es.index(i -> i
                .index(index)
                .id(p.id())
                .refresh(Refresh.WaitFor)
                .document(toDoc(p)));
        Map<String, Object> out = new HashMap<>();
        out.put("id", res.id());
        out.put("result", res.result().jsonValue());
        return out;
    }

    // bulkIndex bundles many index operations into one Bulk request.
    public Map<String, Object> bulkIndex(List<Product> products) throws Exception {
        List<BulkOperation> ops = new ArrayList<>();
        for (Product p : products) {
            ops.add(BulkOperation.of(b -> b.index(IndexOperation.of(io -> io
                    .index(index)
                    .id(p.id())
                    .document(toDoc(p))))));
        }
        BulkResponse res = es.bulk(b -> b.operations(ops).refresh(Refresh.WaitFor));
        Map<String, Object> out = new HashMap<>();
        out.put("took", res.took());
        out.put("errors", res.errors());
        out.put("count", products.size());
        return out;
    }

    // search runs a multi_match with a field boost and fuzziness.
    public Map<String, Object> search(String q, int size) throws Exception {
        SearchResponse<Map> res = es.search(s -> s
                .index(index)
                .size(size)
                .query(qq -> qq.multiMatch(mm -> mm
                        .query(q)
                        .fields("name^3", "description")
                        .fuzziness("AUTO"))), Map.class);

        List<Map<String, Object>> hits = new ArrayList<>();
        for (Hit<Map> h : res.hits().hits()) {
            Map<String, Object> hit = new HashMap<>();
            hit.put("id", h.id());
            hit.put("score", h.score());
            hit.put("source", h.source());
            hits.add(hit);
        }
        Map<String, Object> out = new HashMap<>();
        out.put("total", res.hits().total() != null ? res.hits().total().value() : 0);
        out.put("hits", hits);
        return out;
    }

    // aggregateByCategory counts documents per category with a terms aggregation.
    public Map<String, Object> aggregateByCategory() throws Exception {
        SearchResponse<Void> res = es.search(s -> s
                .index(index)
                .size(0)
                .aggregations("by_category", a -> a.terms(t -> t.field("category").size(20))), Void.class);

        List<Map<String, Object>> buckets = new ArrayList<>();
        res.aggregations().get("by_category").sterms().buckets().array().forEach(b -> {
            Map<String, Object> bucket = new HashMap<>();
            bucket.put("key", b.key().stringValue());
            bucket.put("doc_count", b.docCount());
            buckets.add(bucket);
        });
        Map<String, Object> byCategory = new HashMap<>();
        byCategory.put("buckets", buckets);
        Map<String, Object> out = new HashMap<>();
        out.put("by_category", byCategory);
        return out;
    }

    // getById fetches one document by id, or null if it does not exist.
    public Object getById(String id) throws Exception {
        var res = es.get(g -> g.index(index).id(id), Map.class);
        if (!res.found()) {
            return null;
        }
        return res.source();
    }

    private Map<String, Object> toDoc(Product p) {
        Map<String, Object> doc = new HashMap<>();
        doc.put("name", p.name());
        doc.put("description", p.description());
        doc.put("price", p.price());
        doc.put("category", p.category());
        doc.put("stock", p.stock());
        return doc;
    }
}
