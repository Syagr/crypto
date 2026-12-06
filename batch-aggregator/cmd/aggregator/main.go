package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"net/http"
	"time"

	"batch-aggregator/internal/batch"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP address")
	maxSize := flag.Int("batch-size", 100, "maximum records per batch")
	maxDelay := flag.Duration("batch-delay", 2*time.Second, "maximum waiting time of a batch")
	outDir := flag.String("out", "batches", "directory for batch files")
	flag.Parse()

	b, err := batch.NewBatcher(*maxSize, *maxDelay, *outDir)
	if err != nil {
		log.Fatal(err)
	}
	go b.Run(context.Background())

	mux := http.NewServeMux()
	mux.HandleFunc("POST /records", func(w http.ResponseWriter, r *http.Request) {
		var rec batch.Record
		if err := json.NewDecoder(r.Body).Decode(&rec); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := b.Submit(rec); err != nil {
			http.Error(w, err.Error(), http.StatusUnprocessableEntity)
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]string{"hash": rec.Hash().Hex()})
	})
	mux.HandleFunc("GET /batches", func(w http.ResponseWriter, r *http.Request) {
		type summary struct {
			ID          uint64 `json:"id"`
			RecordCount int    `json:"recordCount"`
			TotalAmount uint64 `json:"totalAmount"`
			SealReason  string `json:"sealReason"`
		}
		out := []summary{}
		for _, bt := range b.Batches() {
			out = append(out, summary{bt.ID, bt.RecordCount, bt.TotalAmount, bt.SealReason})
		}
		writeJSON(w, http.StatusOK, out)
	})
	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, b.Stats())
	})

	log.SetFlags(log.LstdFlags | log.Lmicroseconds) // час у журналі з точністю до мікросекунд
	log.Printf("aggregator listening on %s (batch-size=%d, batch-delay=%v)", *addr, *maxSize, *maxDelay)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
