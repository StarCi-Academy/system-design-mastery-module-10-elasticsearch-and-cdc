package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
)

// Product is the document shape stored in the products index.
type Product struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
	Stock       int     `json:"stock"`
}

var (
	es    *elasticsearch.Client
	index = getenv("ES_INDEX", "products")
)

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// ping retries the Elasticsearch ping while it boots.
func ping() error {
	for i := 0; i < 15; i++ {
		res, err := es.Info()
		if err == nil {
			res.Body.Close()
			return nil
		}
		time.Sleep(2 * time.Second)
	}
	return fmt.Errorf("elasticsearch is not reachable")
}

// ensureIndex creates the products index with an explicit mapping if absent.
func ensureIndex() error {
	exists, err := es.Indices.Exists([]string{index})
	if err != nil {
		return err
	}
	defer exists.Body.Close()
	if exists.StatusCode == 200 {
		return nil
	}
	mapping := `{
      "mappings": {
        "properties": {
          "name": { "type": "text", "analyzer": "standard" },
          "description": { "type": "text" },
          "price": { "type": "double" },
          "category": { "type": "keyword" },
          "stock": { "type": "integer" }
        }
      }
    }`
	res, err := es.Indices.Create(index, es.Indices.Create.WithBody(strings.NewReader(mapping)))
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.IsError() {
		return fmt.Errorf("create index failed: %s", res.String())
	}
	return nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// indexOne writes a single document and waits until it is searchable.
func indexOne(w http.ResponseWriter, r *http.Request) {
	var p Product
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_request"})
		return
	}
	body, _ := json.Marshal(map[string]any{
		"name": p.Name, "description": p.Description, "price": p.Price,
		"category": p.Category, "stock": p.Stock,
	})
	res, err := es.Index(index, bytes.NewReader(body),
		es.Index.WithDocumentID(p.ID),
		es.Index.WithRefresh("wait_for"),
		es.Index.WithContext(context.Background()),
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer res.Body.Close()
	var parsed struct {
		ID     string `json:"_id"`
		Result string `json:"result"`
	}
	json.NewDecoder(res.Body).Decode(&parsed)
	writeJSON(w, http.StatusCreated, map[string]any{"id": parsed.ID, "result": parsed.Result})
}

// bulkIndex bundles many index operations into one Bulk request.
func bulkIndex(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		Products []Product `json:"products"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_request"})
		return
	}
	var buf bytes.Buffer
	for _, p := range payload.Products {
		meta, _ := json.Marshal(map[string]any{"index": map[string]any{"_index": index, "_id": p.ID}})
		doc, _ := json.Marshal(map[string]any{
			"name": p.Name, "description": p.Description, "price": p.Price,
			"category": p.Category, "stock": p.Stock,
		})
		buf.Write(meta)
		buf.WriteByte('\n')
		buf.Write(doc)
		buf.WriteByte('\n')
	}
	res, err := es.Bulk(bytes.NewReader(buf.Bytes()), es.Bulk.WithRefresh("wait_for"))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer res.Body.Close()
	var parsed struct {
		Took   int  `json:"took"`
		Errors bool `json:"errors"`
	}
	json.NewDecoder(res.Body).Decode(&parsed)
	writeJSON(w, http.StatusCreated, map[string]any{
		"took": parsed.Took, "errors": parsed.Errors, "count": len(payload.Products),
	})
}

// search runs a multi_match with a field boost and fuzziness.
func search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	query := map[string]any{
		"size": 10,
		"query": map[string]any{
			"multi_match": map[string]any{
				"query":     q,
				"fields":    []string{"name^3", "description"},
				"fuzziness": "AUTO",
			},
		},
	}
	body, _ := json.Marshal(query)
	res, err := es.Search(
		es.Search.WithIndex(index),
		es.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer res.Body.Close()
	var parsed struct {
		Hits struct {
			Total struct {
				Value int `json:"value"`
			} `json:"total"`
			Hits []struct {
				ID     string          `json:"_id"`
				Score  *float64        `json:"_score"`
				Source json.RawMessage `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}
	json.NewDecoder(res.Body).Decode(&parsed)
	hits := make([]map[string]any, 0, len(parsed.Hits.Hits))
	for _, h := range parsed.Hits.Hits {
		hits = append(hits, map[string]any{"id": h.ID, "score": h.Score, "source": h.Source})
	}
	writeJSON(w, http.StatusOK, map[string]any{"total": parsed.Hits.Total.Value, "hits": hits})
}

// aggregations counts documents per category with a terms aggregation.
func aggregations(w http.ResponseWriter, r *http.Request) {
	query := map[string]any{
		"size": 0,
		"aggs": map[string]any{
			"by_category": map[string]any{
				"terms": map[string]any{"field": "category", "size": 20},
			},
		},
	}
	body, _ := json.Marshal(query)
	res, err := es.Search(
		es.Search.WithIndex(index),
		es.Search.WithBody(bytes.NewReader(body)),
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer res.Body.Close()
	var parsed struct {
		Aggregations json.RawMessage `json:"aggregations"`
	}
	json.NewDecoder(res.Body).Decode(&parsed)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(parsed.Aggregations)
}

// getByID fetches one document by id.
func getByID(w http.ResponseWriter, id string) {
	res, err := es.Get(index, id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
		return
	}
	var parsed struct {
		Source json.RawMessage `json:"_source"`
	}
	json.NewDecoder(res.Body).Decode(&parsed)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(parsed.Source)
}

func main() {
	cfg := elasticsearch.Config{Addresses: []string{getenv("ES_NODE", "http://localhost:9200")}}
	var err error
	es, err = elasticsearch.NewClient(cfg)
	if err != nil {
		log.Fatalf("es client: %v", err)
	}
	if err := ping(); err != nil {
		log.Fatalf("ping: %v", err)
	}
	if err := ensureIndex(); err != nil {
		log.Fatalf("ensure index: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/products/bulk", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			bulkIndex(w, r)
			return
		}
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
	})
	mux.HandleFunc("/products/search", search)
	mux.HandleFunc("/products/aggregations", aggregations)
	mux.HandleFunc("/products", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			indexOne(w, r)
			return
		}
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
	})
	mux.HandleFunc("/products/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/products/")
		if id == "" || strings.Contains(id, "/") {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
			return
		}
		getByID(w, id)
	})

	port := getenv("PORT", "3000")
	log.Printf("search-api listening on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal(err)
	}
	_ = io.Discard
}
