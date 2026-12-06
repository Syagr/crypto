package main

import (
	"fmt"
	"sort"
)

// Transaction моделює транзакцію Ethereum (EIP-1559)
type Transaction struct {
	ID             string
	Sender         string
	Nonce          uint64
	GasLimit       uint64
	MaxFeePerGas   uint64
	MaxPriorityFee uint64
	Value          string
}

// MempoolPool представляє пул очікування транзакцій
type MempoolPool struct {
	Transactions []Transaction
}

// BlockResult містить звіт про формування блоку та відхилені транзакції
type BlockResult struct {
	Included  []Transaction
	Rejected  map[string]string // ID транзакції -> Причина відхилення
	Remaining []Transaction
}

// Перевірка допустимості комісії та базових параметрів
func ValidateTransaction(tx Transaction, baseFeePerGas uint64) (string, bool) {
	if tx.ID == "" || tx.Sender == "" {
		return "Некоректні параметри: відсутній ID або відправник", false
	}
	if tx.MaxPriorityFee > tx.MaxFeePerGas {
		return "Некоректна комісія: maxPriorityFeePerGas перевищує maxFeePerGas", false
	}
	if tx.MaxFeePerGas < baseFeePerGas {
		return "Некоректна комісія: maxFeePerGas нижча за базову комісію мережі (baseFeePerGas)", false
	}
	return "", true
}

// Розрахунок ефективної ціни газу (Effective Gas Price) для EIP-1559
func CalculateEffectiveGasPrice(baseFeePerGas, maxFeePerGas, maxPriorityFee uint64) uint64 {
	tip := maxFeePerGas - baseFeePerGas
	if tip > maxPriorityFee {
		tip = maxPriorityFee
	}
	return baseFeePerGas + tip
}

// Комплексний відбір транзакцій до умовного блоку з урахуванням Nonce та ліміту газу блоку
func BuildBlock(pool []Transaction, baseFeePerGas uint64, blockGasLimit uint64, expectedNonces map[string]uint64) BlockResult {
	var validTxs []Transaction
	rejected := make(map[string]string)
	var remaining []Transaction

	// 1. Первинна валідація комісій
	for _, tx := range pool {
		if reason, ok := ValidateTransaction(tx, baseFeePerGas); !ok {
			rejected[tx.ID] = reason
		} else {
			validTxs = append(validTxs, tx)
		}
	}

	// 2. Сортування транзакцій за ефективною ціною газу (пріоритетом) у спадному порядку
	sort.Slice(validTxs, func(i, j int) bool {
		priceI := CalculateEffectiveGasPrice(baseFeePerGas, validTxs[i].MaxFeePerGas, validTxs[i].MaxPriorityFee)
		priceJ := CalculateEffectiveGasPrice(baseFeePerGas, validTxs[j].MaxFeePerGas, validTxs[j].MaxPriorityFee)
		return priceI > priceJ
	})

	var included []Transaction
	var totalGasUsed uint64

	// Спрощений трекінг очікуваного Nonce для кожного відправника під час відбору
	currentNonces := make(map[string]uint64)
	for sender, nonce := range expectedNonces {
		currentNonces[sender] = nonce
	}

	for _, tx := range validTxs {
		expectedNonce, exists := currentNonces[tx.Sender]
		if !exists {
			// Якщо це перша транзакція від цього відправника в раунді
			expectedNonce = tx.Nonce
			currentNonces[tx.Sender] = expectedNonce
		}

		// Перевірка послідовності Nonce (відсутність пропусків / очікування попередньої)
		if tx.Nonce > expectedNonce {
			rejected[tx.ID] = fmt.Sprintf("Пропуск у послідовності Nonce: очікується %d, отримано %d", expectedNonce, tx.Nonce)
			remaining = append(remaining, tx)
			continue
		}
		if tx.Nonce < expectedNonce {
			rejected[tx.ID] = fmt.Sprintf("Застарілий або повторний Nonce: очікується %d, отримано %d", expectedNonce, tx.Nonce)
			continue
		}

		// Перевірка ліміту газу блоку
		if totalGasUsed+tx.GasLimit > blockGasLimit {
			rejected[tx.ID] = "Перевищено ліміт сумарного газу умового блоку (Block Gas Limit)"
			remaining = append(remaining, tx)
			continue
		}

		// Включення до блоку
		included = append(included, tx)
		totalGasUsed += tx.GasLimit
		currentNonces[tx.Sender] = expectedNonce + 1
	}

	return BlockResult{
		Included:  included,
		Rejected:  rejected,
		Remaining: remaining,
	}
}

func main() {
	fmt.Println("=== ЛАБОРАТОРНА РОБОТА №5: ПУЛ ТРАНЗАКЦІЙ ТА ЇХ ВІДБІР (EIP-1559) ===")

	// Базова комісія мережі
	var baseFeePerGas uint64 = 15
	// Ліміт газу умовного блоку
	var blockGasLimit uint64 = 100000

	// Початковий набір тестових транзакцій (включно з помилковими для демонстрації валідації)
	initialPool := []Transaction{
		{ID: "TX-01", Sender: "0xAlice", Nonce: 0, GasLimit: 21000, MaxFeePerGas: 50, MaxPriorityFee: 5},
		{ID: "TX-02", Sender: "0xAlice", Nonce: 1, GasLimit: 21000, MaxFeePerGas: 45, MaxPriorityFee: 4},
		{ID: "TX-03", Sender: "0xBob", Nonce: 0, GasLimit: 50000, MaxFeePerGas: 30, MaxPriorityFee: 2},
		{ID: "TX-04", Sender: "0xCharlie", Nonce: 0, GasLimit: 30000, MaxFeePerGas: 10, MaxPriorityFee: 2}, // Відхилена: нижче baseFee
		{ID: "TX-05", Sender: "0xBob", Nonce: 2, GasLimit: 21000, MaxFeePerGas: 35, MaxPriorityFee: 3},     // Пропуск Nonce (очікується 1)
		{ID: "TX-06", Sender: "0xDave", Nonce: 0, GasLimit: 90000, MaxFeePerGas: 60, MaxPriorityFee: 10},   // Займає майже весь блок
		{ID: "TX-07", Sender: "0xEve", Nonce: 0, GasLimit: 30000, MaxFeePerGas: 40, MaxPriorityFee: 6},     // Не поміститься через gas limit блоку
	}

	expectedNonces := map[string]uint64{
		"0xAlice":   0,
		"0xBob":     0,
		"0xCharlie": 0,
		"0xDave":    0,
		"0xEve":     0,
	}

	fmt.Printf("\n[СТАТУС] Базова комісія (BaseFee): %d Gwei | Ліміт газу блоку: %d\n", baseFeePerGas, blockGasLimit)
	fmt.Printf("Всього транзакцій у вхідному пулі: %d\n", len(initialPool))

	// Запуск формування блоку
	result := BuildBlock(initialPool, baseFeePerGas, blockGasLimit, expectedNonces)

	fmt.Println("\n--- 1. ВІДХИЛЕНІ ТРАНЗАКЦІЇ ТА ПРИЧИНИ ---")
	for id, reason := range result.Rejected {
		fmt.Printf(" [X] %s: %s\n", id, reason)
	}

	fmt.Println("\n--- 2. ВІДІБРАНІ ТРАНЗАКЦІЇ ДО УМОВНОГО БЛОКУ ---")
	var totalBlockGas uint64
	for _, tx := range result.Included {
		effPrice := CalculateEffectiveGasPrice(baseFeePerGas, tx.MaxFeePerGas, tx.MaxPriorityFee)
		fmt.Printf(" [OK] ID: %s | Відправник: %s | Nonce: %d | Gas: %d | Eff.Price: %d Gwei\n",
			tx.ID, tx.Sender, tx.Nonce, tx.GasLimit, effPrice)
		totalBlockGas += tx.GasLimit
	}
	fmt.Printf("Сумарно використано газу в блоці: %d / %d\n", totalBlockGas, blockGasLimit)

	fmt.Println("\n--- 3. ТРАНЗАКЦІЇ, ЩО ЗАЛИШИЛИСЬ У ПУЛІ (ОЧІКУЮТЬ НА ПОПЕРЕДНІЙ NONCE АБО ГАЗ) ---")
	if len(result.Remaining) == 0 {
		fmt.Println(" Немає транзакцій, що залишилися в очікуванні.")
	} else {
		for _, tx := range result.Remaining {
			fmt.Printf(" [-] ID: %s | Відправник: %s | Nonce: %d\n", tx.ID, tx.Sender, tx.Nonce)
		}
	}
}
