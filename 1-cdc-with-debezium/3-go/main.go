package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/segmentio/kafka-go"
)

// config holds settings read once at startup from the environment.
type config struct {
	httpPort     string
	kafkaBrokers []string
	cdcTopic     string
	esNode       string
	esIndex      string
}

func loadConfig() config {
	get := func(k, def string) string {
		if v := os.Getenv(k); v != "" {
			return v
		}
		return def
	}
	return config{
		httpPort:     get("HTTP_PORT", "3000"),
		kafkaBrokers: strings.Split(get("KAFKA_BROKERS", "kafka:9092"), ","),
		cdcTopic:     get("CDC_TOPIC", "cdc.public.products"),
		esNode:       get("ES_NODE", "http://elasticsearch:9200"),
		esIndex:      get("ES_INDEX", "products"),
	}
}

// debeziumEvent is the shape of a Debezium change event (JSON value converter).
type debeziumEvent struct {
	Payload struct {
		Op     string                 `json:"op"`
		Before map[string]interface{} `json:"before"`
		After  map[string]interface{} `json:"after"`
	} `json:"payload"`
}

type stats struct {
	mu       sync.Mutex
	Received int `json:"received"`
	Indexed  int `json:"indexed"`
	Deleted  int `json:"deleted"`
}

func main() {
	cfg := loadConfig()
	es, err := elasticsearch.NewClient(elasticsearch.Config{Addresses: []string{cfg.esNode}})
	if err != nil {
		log.Fatalf("elasticsearch client: %v", err)
	}
	st := &stats{}

	// Tiny HTTP server for the health and stats flows.
	http.HandleFunc("/api/cdc/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]string{"status": "ok"})
	})
	http.HandleFunc("/api/cdc/stats", func(w http.ResponseWriter, _ *http.Request) {
		st.mu.Lock()
		defer st.mu.Unlock()
		writeJSON(w, st)
	})
	go func() {
		log.Printf("search-consumer http listening on :%s", cfg.httpPort)
		if err := http.ListenAndServe(":"+cfg.httpPort, nil); err != nil {
			log.Fatalf("http server: %v", err)
		}
	}()

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  cfg.kafkaBrokers,
		Topic:    cfg.cdcTopic,
		GroupID:  "search-consumer-group",
		MinBytes: 1,
		MaxBytes: 10e6,
	})
	defer reader.Close()
	log.Printf("search-consumer subscribed to %s", cfg.cdcTopic)

	ctx := context.Background()
	for {
		m, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("read error, retrying in 3s: %v", err)
			time.Sleep(3 * time.Second)
			continue
		}
		handleMessage(es, cfg.esIndex, m.Value, st)
	}
}

// handleMessage folds c/u/r into an idempotent upsert by id and d into a
// delete-by-id. Both operations are idempotent, which is mandatory because
// Kafka delivery is at-least-once.
func handleMessage(es *elasticsearch.Client, index string, raw []byte, st *stats) {
	if len(raw) == 0 {
		return
	}
	st.mu.Lock()
	st.Received++
	st.mu.Unlock()

	var evt debeziumEvent
	if err := json.Unmarshal(raw, &evt); err != nil {
		log.Printf("unmarshal error: %v", err)
		return
	}
	op := evt.Payload.Op

	switch op {
	case "c", "u", "r":
		// c=create, u=update, r=snapshot read — all carry the new row in `after`.
		if evt.Payload.After == nil {
			return
		}
		id := idOf(evt.Payload.After)
		body, _ := json.Marshal(evt.Payload.After)
		res, err := es.Index(index, bytes.NewReader(body), es.Index.WithDocumentID(id))
		if err == nil && res != nil {
			res.Body.Close()
		}
		st.mu.Lock()
		st.Indexed++
		st.mu.Unlock()
		log.Printf("[%s] indexed id=%s", op, id)
	case "d":
		// d=delete — `before` holds the old row (thanks to REPLICA IDENTITY FULL).
		if evt.Payload.Before == nil {
			return
		}
		id := idOf(evt.Payload.Before)
		// Ignore the 404: the doc may already be gone on consumer replay.
		res, err := es.Delete(index, id)
		if err == nil && res != nil {
			res.Body.Close()
		}
		st.mu.Lock()
		st.Deleted++
		st.mu.Unlock()
		log.Printf("[d] deleted id=%s", id)
	}
}

func idOf(row map[string]interface{}) string {
	return fmt.Sprintf("%v", row["id"])
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("content-type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
