// Консольний Read-Only клієнт реєстру творів мистецтва (go-ethereum).
// Читає глобальний стан без транзакцій: eth_chainId, eth_blockNumber, eth_getBalance,
// eth_getStorageAt, eth_call (view-функції) та eth_getLogs (події).
//
// Запуск: go run . http://127.0.0.1:8545 <CONTRACT_ADDRESS>
package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

var statusNames = []string{"Active", "InMaintenance", "Decommissioned"}

func statusName(s uint8) string {
	if int(s) < len(statusNames) {
		return statusNames[s]
	}
	return "Unknown"
}

func main() {
	if len(os.Args) < 3 {
		log.Fatal("Використання: go run . <RPC_URL> <CONTRACT_ADDRESS>")
	}
	rpcURL, contractHex := os.Args[1], os.Args[2]
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 1. Read-Only RPC-провайдер
	client, err := ethclient.DialContext(ctx, rpcURL)
	if err != nil {
		log.Fatalf("Помилка підключення до RPC %s: %v", rpcURL, err)
	}
	defer client.Close()

	// 2. Параметри мережі
	chainID, err := client.ChainID(ctx)
	if err != nil {
		log.Fatalf("Не вдалося отримати Chain ID: %v", err)
	}
	block, err := client.BlockNumber(ctx)
	if err != nil {
		log.Fatalf("Не вдалося отримати номер блоку: %v", err)
	}
	fmt.Printf("=== Підключено до RPC: %s ===\n", rpcURL)
	fmt.Printf("Chain ID: %s | Останній блок: %d\n", chainID, block)

	if !common.IsHexAddress(contractHex) {
		log.Fatal("Некоректна адреса смартконтракту")
	}
	addr := common.HexToAddress(contractHex)

	// 3. Глобальний стан облікового запису контракту
	code, err := client.CodeAt(ctx, addr, nil)
	if err != nil || len(code) == 0 {
		log.Fatalf("За адресою %s немає байткоду контракту", addr.Hex())
	}
	bal, _ := client.BalanceAt(ctx, addr, nil)
	nonce, _ := client.NonceAt(ctx, addr, nil)
	fmt.Printf("Контракт %s | байткод: %d байт | balance: %s wei | nonce: %d\n",
		addr.Hex(), len(code), bal, nonce)

	// 4. Пряме читання сховища EVM: слот 0 = artworksCount
	slot0, err := client.StorageAt(ctx, addr, common.Hash{}, nil)
	if err != nil {
		log.Fatalf("eth_getStorageAt: %v", err)
	}
	fmt.Printf("Storage slot 0 (raw): 0x%x  => %s\n", slot0, new(big.Int).SetBytes(slot0))

	// 5. Типізована обгортка, згенерована abigen
	registry, err := NewArtRegistry(addr, client)
	if err != nil {
		log.Fatalf("Помилка ініціалізації контракту: %v", err)
	}
	callOpts := &bind.CallOpts{Context: ctx}

	count, err := registry.ArtworksCount(callOpts) // eth_call
	if err != nil {
		log.Fatalf("Помилка читання artworksCount: %v", err)
	}
	fmt.Printf("artworksCount() через eth_call: %s (збігається зі слотом 0: %v)\n",
		count, count.Cmp(new(big.Int).SetBytes(slot0)) == 0)

	// 6. Реєстр творів
	fmt.Println("\n=== Реєстр прав власності на твори мистецтва ===")
	for i := int64(1); i <= count.Int64(); i++ {
		a, err := registry.GetArtwork(callOpts, big.NewInt(i))
		if err != nil {
			log.Printf("Помилка читання твору #%d: %v", i, err)
			continue
		}
		fmt.Printf("[ID %s] %s | «%s» | автор: %s | статус: %s | власник: %s | оновлено: %s\n",
			a.Id, a.RegistryNumber, a.Title, a.Artist, statusName(a.Status), a.Owner.Hex(),
			time.Unix(a.UpdatedAt.Int64(), 0).Format("2006-01-02 15:04:05"))
	}

	// 7. Розташування mapping у сховищі: artworks[1] починається зі слота keccak256(1 . 1)
	if count.Int64() >= 1 {
		key := common.LeftPadBytes(big.NewInt(1).Bytes(), 32)
		mslot := common.LeftPadBytes(big.NewInt(1).Bytes(), 32)
		base := new(big.Int).SetBytes(crypto.Keccak256(key, mslot))
		ownerSlot := common.BigToHash(new(big.Int).Add(base, big.NewInt(4))) // owner + status упаковані
		raw, err := client.StorageAt(ctx, addr, ownerSlot, nil)
		if err == nil && len(raw) == 32 {
			fmt.Printf("\nartworks[1]: базовий слот keccak256(1,1) = 0x%x\n", base)
			fmt.Printf("слот +4 (owner | status упаковані): 0x%x\n", raw)
			fmt.Printf("  owner  = %s\n  status = %s\n",
				common.BytesToAddress(raw[12:32]).Hex(), statusName(raw[11]))
		}
	}

	// 8. Історія подій (eth_getLogs)
	filter := &bind.FilterOpts{Start: 0, Context: ctx}

	fmt.Println("\n=== Події ArtworkRegistered ===")
	if it, err := registry.FilterArtworkRegistered(filter, nil, nil); err == nil {
		for it.Next() {
			e := it.Event
			fmt.Printf("Блок #%d | ID %s | %s | «%s» | власник %s\n",
				e.Raw.BlockNumber, e.Id, e.RegistryNumber, e.Title, e.Owner.Hex())
		}
		it.Close()
	} else {
		log.Printf("Помилка фільтрації: %v", err)
	}

	fmt.Println("\n=== Події ArtworkStatusUpdated ===")
	if it, err := registry.FilterArtworkStatusUpdated(filter, nil, nil); err == nil {
		for it.Next() {
			e := it.Event
			fmt.Printf("Блок #%d | ID %s | %s -> %s | змінив %s\n",
				e.Raw.BlockNumber, e.Id, statusName(e.OldStatus), statusName(e.NewStatus), e.UpdatedBy.Hex())
		}
		it.Close()
	}

	fmt.Println("\n=== Події OwnershipTransferred ===")
	if it, err := registry.FilterOwnershipTransferred(filter, nil, nil, nil); err == nil {
		for it.Next() {
			e := it.Event
			fmt.Printf("Блок #%d | ID %s | %s -> %s\n",
				e.Raw.BlockNumber, e.Id, e.PreviousOwner.Hex(), e.NewOwner.Hex())
		}
		it.Close()
	}

	fmt.Println("\nЧитання стану блокчейну завершено (жодної транзакції не створено).")
}
