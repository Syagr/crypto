package main

import (
	"crypto/sha256"
	"fmt"
	"time"
)

// Структура блоку
type Block struct {
	Data      string
	Timestamp time.Time
	Hash      string
}

// Функція обчислення хешу
func calculateHash(data string, timestamp time.Time) string {
	input := data + timestamp.String()
	hash := sha256.Sum256([]byte(input))
	return fmt.Sprintf("%x", hash)
}

// Функція створення нового блоку
func NewBlock(data string) Block {
	timestamp := time.Now()
	block := Block{
		Data:      data,
		Timestamp: timestamp,
	}
	block.Hash = calculateHash(block.Data, block.Timestamp)
	return block
}

// Функція перевірки цілісності
func isValid(block Block) bool {
	calculatedHash := calculateHash(block.Data, block.Timestamp)
	return calculatedHash == block.Hash
}

// Функція виведення блоку
func printBlock(block Block) {
	fmt.Println("-------------------------------")
	fmt.Println("BLOCK")
	fmt.Println("Data:", block.Data)
	fmt.Println("Timestamp:", block.Timestamp)
	fmt.Println("Hash:", block.Hash)
	fmt.Println("-------------------------------")
}

func main() {
	// 1. Базова частина роботи
	block := NewBlock("Transaction: Alice -> Bob, 10")
	fmt.Println("=== ОРИГІНАЛЬНИЙ БЛОК ===")
	printBlock(block)
	fmt.Println("Block valid:", isValid(block))

	// 2. ІНДИВІДУАЛЬНЕ ЗАВДАННЯ (Варіант 18)
	// Експеримент із одним символом
	fmt.Println("\n=== ІНДИВІДУАЛЬНЕ ЗАВДАННЯ (Варіант 18) ===")
	fmt.Println("Змінюємо лише ОДИН символ у Data (змінимо '0' на '1')...")

	originalHash := block.Hash
	block.Data = "Transaction: Alice -> Bob, 11" // Зміна одного символу

	fmt.Println("\nПісля зміни даних (без оновлення хешу):")
	printBlock(block)
	fmt.Println("Block valid:", isValid(block)) // Має бути false

	newHash := calculateHash(block.Data, block.Timestamp)
	fmt.Println("\n--- ПОРІВНЯННЯ ХЕШІВ ---")
	fmt.Println("Оригінальний хеш (до зміни)   :", originalHash)
	fmt.Println("Новий хеш (після зміни 1 сим.):", newHash)
	fmt.Println("\nВисновок: Зміна навіть одного символу у Data призводить до повної зміни криптографічного хешу (лавинний ефект).")
}
