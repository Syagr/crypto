package merkle

import (
	"fmt"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

func TestProofsForAllSizes(t *testing.T) {
	for n := 1; n <= 33; n++ {
		leaves := make([]common.Hash, n)
		for i := range leaves {
			leaves[i] = Leaf(crypto.Keccak256Hash([]byte(fmt.Sprint(i))))
		}
		tree := New(leaves)
		for i, leaf := range leaves {
			if !Verify(leaf, tree.Proof(i), tree.Root()) {
				t.Fatalf("n=%d: proof for leaf %d is invalid", n, i)
			}
		}
		fake := Leaf(crypto.Keccak256Hash([]byte("fake")))
		if Verify(fake, tree.Proof(0), tree.Root()) {
			t.Fatalf("n=%d: fake leaf accepted", n)
		}
	}
}
