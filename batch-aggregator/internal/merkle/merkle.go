package merkle

import (
	"bytes"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Tree – дерево Меркла з упорядкованим хешуванням пар (sorted pairs),
// сумісне з перевіркою у смартконтракті.
type Tree struct {
	levels [][]common.Hash // levels[0] – листки, останній рівень – корінь
}

// Leaf обчислює листок дерева: keccak256(keccak256(data)).
// Подвійне хешування відрізняє листки від внутрішніх вузлів.
func Leaf(recordHash common.Hash) common.Hash {
	return crypto.Keccak256Hash(recordHash.Bytes())
}

func hashPair(a, b common.Hash) common.Hash {
	if bytes.Compare(a.Bytes(), b.Bytes()) > 0 {
		a, b = b, a
	}
	return crypto.Keccak256Hash(a.Bytes(), b.Bytes())
}

// New будує дерево. Непарний останній вузол рівня переноситься на наступний рівень без змін.
func New(leaves []common.Hash) *Tree {
	if len(leaves) == 0 {
		return &Tree{levels: [][]common.Hash{{}}}
	}
	t := &Tree{levels: [][]common.Hash{append([]common.Hash(nil), leaves...)}}
	for level := leaves; len(level) > 1; {
		next := make([]common.Hash, 0, (len(level)+1)/2)
		for i := 0; i < len(level); i += 2 {
			if i+1 == len(level) {
				next = append(next, level[i])
			} else {
				next = append(next, hashPair(level[i], level[i+1]))
			}
		}
		t.levels = append(t.levels, next)
		level = next
	}
	return t
}

// Root повертає корінь дерева (спільний доказ усієї партії).
func (t *Tree) Root() common.Hash {
	top := t.levels[len(t.levels)-1]
	if len(top) == 0 {
		return common.Hash{}
	}
	return top[0]
}

// Proof повертає доказ включення (список сусідніх вузлів) для листка з індексом i.
func (t *Tree) Proof(i int) []common.Hash {
	proof := []common.Hash{} // порожній, а не nil: у JSON буде [], а не null (партія з одного запису)
	for _, level := range t.levels[:len(t.levels)-1] {
		sibling := i ^ 1
		if sibling < len(level) {
			proof = append(proof, level[sibling])
		}
		i /= 2
	}
	return proof
}

// Verify перевіряє доказ включення листка в дерево з коренем root.
func Verify(leaf common.Hash, proof []common.Hash, root common.Hash) bool {
	h := leaf
	for _, p := range proof {
		h = hashPair(h, p)
	}
	return h == root
}
