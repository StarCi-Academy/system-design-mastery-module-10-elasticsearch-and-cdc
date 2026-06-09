package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/redis/go-redis/v9"
)

const stateKey = "autocomplete:trie:state"

var seed = []string{"apple", "application", "app store", "app", "banana", "bandwidth"}

type service struct {
	trie *Trie
	rdb  *redis.Client
	ctx  context.Context
}

func (s *service) loadState() {
	saved, err := s.rdb.Get(s.ctx, stateKey).Result()
	if err == nil && saved != "" {
		var words []Suggestion
		if jsonErr := json.Unmarshal([]byte(saved), &words); jsonErr == nil {
			for _, w := range words {
				s.trie.Insert(w.Word, w.Frequency)
			}
			log.Println("Trie restored from Redis")
			return
		}
	}
	s.seedDefaults()
	s.persistState()
}

func (s *service) seedDefaults() {
	for _, w := range seed {
		s.trie.Insert(w, 1)
	}
}

func (s *service) persistState() {
	payload, _ := json.Marshal(s.trie.collectAll())
	s.rdb.Set(s.ctx, stateKey, payload, 0)
}

func (s *service) recordSearch(query string) {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return
	}
	s.trie.Insert(trimmed, 1)
	s.persistState()
}

type searchBody struct {
	Query string `json:"query"`
}

func main() {
	port := getenv("APP_PORT", "3000")
	redisHost := getenv("REDIS_HOST", "127.0.0.1")
	redisPort := getenv("REDIS_PORT", "6379")

	rdb := redis.NewClient(&redis.Options{Addr: redisHost + ":" + redisPort})
	s := &service{trie: NewTrie(), rdb: rdb, ctx: context.Background()}
	s.loadState()

	http.HandleFunc("/api/autocomplete/search", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var body searchBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.Query) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"success": false, "message": "query is required"})
			return
		}
		s.recordSearch(body.Query)
		writeJSON(w, http.StatusCreated, map[string]any{
			"success": true,
			"message": fmt.Sprintf("Recorded search for %q", body.Query),
		})
	})

	http.HandleFunc("/api/autocomplete/suggest", func(w http.ResponseWriter, r *http.Request) {
		prefix := r.URL.Query().Get("prefix")
		limit := 5
		if l := r.URL.Query().Get("limit"); l != "" {
			if parsed, err := strconv.Atoi(l); err == nil {
				limit = parsed
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"prefix":      prefix,
			"suggestions": s.trie.Suggest(prefix, limit),
		})
	})

	log.Printf("autocomplete-service listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
