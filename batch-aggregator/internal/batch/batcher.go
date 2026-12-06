package batch

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	ErrDuplicate = errors.New("duplicate record")
	ErrBadNonce  = errors.New("unexpected nonce")
)

// Batch – партія записів разом з агрегованими показниками.
type Batch struct {
	ID          uint64      `json:"id"`
	CreatedAt   time.Time   `json:"createdAt"`
	RecordCount int         `json:"recordCount"`
	TotalAmount uint64      `json:"totalAmount"`
	DataHash    common.Hash `json:"dataHash"`
	SealReason  string      `json:"sealReason"`
	Records     []Record    `json:"records"`
}

// Batcher приймає записи, перевіряє їх і формує партії
// за розміром (maxSize) або за часом очікування (maxDelay).
type Batcher struct {
	mu       sync.Mutex
	pending  []Record
	firstAt  time.Time
	seen     map[common.Hash]bool
	nonces   map[common.Address]uint64
	batches  []*Batch
	maxSize  int
	maxDelay time.Duration
	outDir   string
	received int
	rejected int
}

func NewBatcher(maxSize int, maxDelay time.Duration, outDir string) (*Batcher, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	return &Batcher{
		seen:     make(map[common.Hash]bool),
		nonces:   make(map[common.Address]uint64),
		maxSize:  maxSize,
		maxDelay: maxDelay,
		outDir:   outDir,
	}, nil
}

// Submit перевіряє запис і додає його до поточної партії.
func (b *Batcher) Submit(r Record) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := r.VerifySignature(); err != nil {
		b.rejected++
		return err
	}
	h := r.Hash()
	if b.seen[h] {
		b.rejected++
		return ErrDuplicate
	}
	if r.Nonce != b.nonces[r.From] {
		b.rejected++
		return fmt.Errorf("%w: want %d, got %d", ErrBadNonce, b.nonces[r.From], r.Nonce)
	}
	b.seen[h] = true
	b.nonces[r.From]++
	b.received++
	if len(b.pending) == 0 {
		b.firstAt = time.Now()
		log.Printf("batch #%d: first record received", len(b.batches)+1)
	}
	b.pending = append(b.pending, r)
	if len(b.pending) >= b.maxSize {
		b.seal("size")
	}
	return nil
}

// Run закриває неповну партію, якщо найстаріший запис чекає довше за maxDelay.
func (b *Batcher) Run(ctx context.Context) {
	ticker := time.NewTicker(b.maxDelay / 4)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			b.mu.Lock()
			if len(b.pending) > 0 && time.Since(b.firstAt) >= b.maxDelay {
				b.seal("timeout")
			}
			b.mu.Unlock()
		}
	}
}

// seal формує партію з накопичених записів. Викликається під b.mu.
func (b *Batcher) seal(reason string) {
	bt := &Batch{
		ID:          uint64(len(b.batches) + 1),
		CreatedAt:   time.Now().UTC(),
		RecordCount: len(b.pending),
		SealReason:  reason,
		Records:     b.pending,
	}
	b.pending = nil
	hashes := make([]byte, 0, len(bt.Records)*32)
	for _, r := range bt.Records {
		bt.TotalAmount += r.Amount
		hashes = append(hashes, r.Hash().Bytes()...)
	}
	bt.DataHash = crypto.Keccak256Hash(hashes)
	b.batches = append(b.batches, bt)
	data, _ := json.MarshalIndent(bt, "", "  ")
	name := filepath.Join(b.outDir, fmt.Sprintf("batch-%06d.json", bt.ID))
	if err := os.WriteFile(name, data, 0o644); err != nil {
		log.Printf("save batch %d: %v", bt.ID, err)
	}
	log.Printf("batch #%d sealed (%s): %d records, total=%d", bt.ID, reason, bt.RecordCount, bt.TotalAmount)
}

// Batches повертає копію списку сформованих партій.
func (b *Batcher) Batches() []*Batch {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]*Batch(nil), b.batches...)
}

// Stats повертає поточну статистику сервісу.
func (b *Batcher) Stats() map[string]int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return map[string]int{
		"received": b.received,
		"rejected": b.rejected,
		"pending":  len(b.pending),
		"batches":  len(b.batches),
	}
}
