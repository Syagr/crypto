package main

import (
	"crypto/sha256"
	"fmt"
	"time"
)

// Структура блоку
type Block struct {
	Transaction  string
	Timestamp    time.Time
	PreviousHash string
	Hash         string
}

// Функція обчислення хешу (враховує транзакцію, час та хеш попереднього блоку)
func calculateHash(transaction string, timestamp time.Time, previousHash string) string {
	input := transaction + timestamp.String() + previousHash
	hash := sha256.Sum256([]byte(input))
	return fmt.Sprintf("%x", hash)
}

// Створення генезис-блоку (перший блок, не має попередника)
func createGenesisBlock() Block {
	timestamp := time.Now()
	transaction := "Genesis Block"
	previousHash := "0"
	hash := calculateHash(transaction, timestamp, previousHash)
	return Block{Transaction: transaction, Timestamp: timestamp, PreviousHash: previousHash, Hash: hash}
}

// Створення нового блоку
func NewBlock(transaction string, previousHash string) Block {
	timestamp := time.Now()
	hash := calculateHash(transaction, timestamp, previousHash)
	return Block{Transaction: transaction, Timestamp: timestamp, PreviousHash: previousHash, Hash: hash}
}

// Додавання блоку до ланцюжка
func addBlock(blockchain []Block, transaction string) []Block {
	lastBlock := blockchain[len(blockchain)-1]
	newBlock := NewBlock(transaction, lastBlock.Hash)
	return append(blockchain, newBlock)
}

// Перевірка валідності ланцюжка
func isChainValid(blockchain []Block) bool {
	for i := 1; i < len(blockchain); i++ {
		currentBlock := blockchain[i]
		previousBlock := blockchain[i-1]

		// Перевірка власного хешу
		if currentBlock.Hash != calculateHash(currentBlock.Transaction, currentBlock.Timestamp, currentBlock.PreviousHash) {
			return false
		}
		// Перевірка зв'язку (PreviousHash має дорівнювати Hash попереднього)
		if currentBlock.PreviousHash != previousBlock.Hash {
			return false
		}
	}
	return true
}

// === ІНДИВІДУАЛЬНЕ ЗАВДАННЯ (Варіант 18) ===
func printBlockchainStructure(blockchain []Block) {
	fmt.Println("\n=== СТРУКТУРА БЛОКЧЕЙНУ (Варіант 18) ===")
	
	// Виведення у вигляді Block 0 -> Block 1 -> ...
	for i := 0; i < len(blockchain); i++ {
		fmt.Printf("Block %d", i)
		if i < len(blockchain)-1 {
			fmt.Print(" -> ")
		}
	}
	
	fmt.Println("\n\nДетальна інформація по кожному блоку:")
	for i := 0; i < len(blockchain); i++ {
		hasPrev := "Так"
		hasNext := "Так"
		
		if i == 0 {
			hasPrev = "Ні (Генезис-блок)"
		}
		if i == len(blockchain)-1 {
			hasNext = "Ні (Останній блок)"
		}
		
		fmt.Printf("[Block %d] Попередній: %s | Наступний: %s | Tx: %s\n", i, hasPrev, hasNext, blockchain[i].Transaction)
	}
	fmt.Println("========================================")
}

// Допоміжна функція для виведення блоку
func printBlock(b Block, index int) {
	fmt.Printf("\n--- Block %d ---\n", index)
	fmt.Printf("Transaction : %s\n", b.Transaction)
	fmt.Printf("Timestamp   : %s\n", b.Timestamp.Format(time.RFC3339Nano))
	fmt.Printf("Prev. Hash  : %s\n", b.PreviousHash)
	fmt.Printf("Hash        : %s\n", b.Hash)
}

func main() {
	var blockchain []Block

	// 1. Створюємо генезис-блок
	blockchain = append(blockchain, createGenesisBlock())

	// 2. Додаємо нові блоки
	time.Sleep(time.Millisecond * 10) // невелика затримка, щоб Timestamp точно відрізнявся
	blockchain = addBlock(blockchain, "Alice pays Bob 50 BTC")
	
	time.Sleep(time.Millisecond * 10)
	blockchain = addBlock(blockchain, "Bob pays Charlie 20 BTC")

	// 3. Виводимо всі блоки
	fmt.Println("=== ВСІ БЛОКИ ЛАНЦЮЖКА ===")
	for i, b := range blockchain {
		printBlock(b, i)
	}

	// 4. Перевіряємо валідність
	fmt.Printf("\nIs blockchain valid? %t\n", isChainValid(blockchain))

	// 5. Виконуємо індивідуальне завдання (Варіант 18)
	printBlockchainStructure(blockchain)
}