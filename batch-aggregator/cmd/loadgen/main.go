package main

import (
	"bytes"
	"crypto/ecdsa"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"batch-aggregator/internal/batch"

	"github.com/ethereum/go-ethereum/crypto"
)

func main() {
	url := flag.String("url", "http://127.0.0.1:8080/records", "aggregator endpoint")
	senders := flag.Int("senders", 10, "number of concurrent senders")
	perSender := flag.Int("per-sender", 50, "records per sender")
	flag.Parse()

	keys := make([]*ecdsa.PrivateKey, *senders)
	for i := range keys {
		k, err := crypto.GenerateKey()
		if err != nil {
			log.Fatal(err)
		}
		keys[i] = k
	}

	var ok, failed atomic.Int64
	start := time.Now()
	var wg sync.WaitGroup
	for i, key := range keys {
		wg.Add(1)
		go func(i int, key *ecdsa.PrivateKey) {
			defer wg.Done()
			from := crypto.PubkeyToAddress(key.PublicKey)
			to := crypto.PubkeyToAddress(keys[(i+1)%len(keys)].PublicKey)
			for n := 0; n < *perSender; n++ {
				rec := batch.Record{From: from, To: to, Amount: uint64(rand.Intn(1000) + 1), Nonce: uint64(n)}
				if err := rec.Sign(key); err != nil {
					log.Fatal(err)
				}
				body, _ := json.Marshal(rec)
				resp, err := http.Post(*url, "application/json", bytes.NewReader(body))
				if err != nil || resp.StatusCode != http.StatusAccepted {
					failed.Add(1)
				} else {
					ok.Add(1)
				}
				if resp != nil {
					resp.Body.Close()
				}
			}
		}(i, key)
	}
	wg.Wait()
	elapsed := time.Since(start)
	fmt.Printf("sent: %d ok, %d failed in %v\n", ok.Load(), failed.Load(), elapsed.Round(time.Millisecond))
	fmt.Printf("throughput: %.0f records/s\n", float64(ok.Load())/elapsed.Seconds())
}
