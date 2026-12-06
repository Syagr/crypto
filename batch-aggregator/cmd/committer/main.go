package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"batch-aggregator/internal/batch"
	"batch-aggregator/internal/merkle"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

type proofEntry struct {
	Index  int           `json:"index"`
	Record batch.Record  `json:"record"`
	Proof  []common.Hash `json:"proof"`
}

type proofFile struct {
	BatchID    uint64       `json:"batchId"`
	MerkleRoot common.Hash  `json:"merkleRoot"`
	Proofs     []proofEntry `json:"proofs"`
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	batchFile := flag.String("batch", "batches/batch-000001.json", "batch file from the aggregator")
	rpcURL := flag.String("rpc", "http://127.0.0.1:8545", "JSON-RPC endpoint")
	contractAddr := flag.String("contract", "", "BatchCommitment contract address")
	artifact := flag.String("artifact", "contracts/out/BatchCommitment.sol/BatchCommitment.json", "Foundry artifact with ABI")
	keyHex := flag.String("key", "", "operator private key (hex, without 0x)")
	flag.Parse()

	// 1. Зчитування партії, сформованої off-chain сервісом.
	var bt batch.Batch
	data, err := os.ReadFile(*batchFile)
	check(err)
	check(json.Unmarshal(data, &bt))

	// 2. Побудова дерева Меркла та доказів включення.
	leaves := make([]common.Hash, len(bt.Records))
	for i, r := range bt.Records {
		leaves[i] = merkle.Leaf(r.Hash())
	}
	tree := merkle.New(leaves)
	root := tree.Root()
	pf := proofFile{BatchID: bt.ID, MerkleRoot: root}
	for i, r := range bt.Records {
		p := tree.Proof(i)
		if !merkle.Verify(leaves[i], p, root) {
			log.Fatalf("local proof check failed for record %d", i)
		}
		pf.Proofs = append(pf.Proofs, proofEntry{Index: i, Record: r, Proof: p})
	}
	fmt.Printf("batch #%d: %d records, merkle root %s\n", bt.ID, bt.RecordCount, root.Hex())
	check(os.MkdirAll("proofs", 0o755))
	out, _ := json.MarshalIndent(pf, "", "  ")
	proofPath := filepath.Join("proofs", fmt.Sprintf("proofs-%06d.json", bt.ID))
	check(os.WriteFile(proofPath, out, 0o644))
	fmt.Println("proofs saved to", proofPath)

	if *contractAddr == "" || *keyHex == "" {
		fmt.Println("no -contract/-key given: on-chain commit skipped")
		return
	}

	// 3. Підключення до вузла та контракту (ABI береться з артефакту Foundry).
	ctx := context.Background()
	client, err := ethclient.Dial(*rpcURL)
	check(err)
	art, err := os.ReadFile(*artifact)
	check(err)
	var foundryArtifact struct {
		ABI json.RawMessage `json:"abi"`
	}
	check(json.Unmarshal(art, &foundryArtifact))
	parsed, err := abi.JSON(strings.NewReader(string(foundryArtifact.ABI)))
	check(err)
	contract := bind.NewBoundContract(common.HexToAddress(*contractAddr), parsed, client, client, client)

	key, err := crypto.HexToECDSA(strings.TrimPrefix(*keyHex, "0x"))
	check(err)
	chainID, err := client.ChainID(ctx)
	check(err)
	auth, err := bind.NewKeyedTransactorWithChainID(key, chainID)
	check(err)

	// 4. Запис спільного доказу партії в блокчейн.
	tx, err := contract.Transact(auth, "commitBatch",
		new(big.Int).SetUint64(bt.ID), root, uint64(bt.RecordCount), new(big.Int).SetUint64(bt.TotalAmount))
	check(err)
	fmt.Println("commit tx sent:", tx.Hash().Hex())
	receipt, err := bind.WaitMined(ctx, client, tx)
	check(err)
	fmt.Printf("mined in block %d, status=%d, gasUsed=%d\n", receipt.BlockNumber, receipt.Status, receipt.GasUsed)
}
