package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

type Block struct {
	Index        int
	Timestamp    string
	Transactions []string
	PrevHash     string
	MerkleRoot   string
	Hash         string
}

type Validator struct {
	ID        int
	Name      string
	Available bool
}

func sha256Hex(data string) string {
	hash := sha256.Sum256([]byte(data))
	return hex.EncodeToString(hash[:])
}

func CalculateMerkleRoot(transactions []string) string {
	if len(transactions) == 0 {
		return ""
	}

	level := make([]string, 0, len(transactions))
	for _, transaction := range transactions {
		level = append(level, sha256Hex(transaction))
	}

	for len(level) > 1 {
		if len(level)%2 != 0 {
			level = append(level, level[len(level)-1])
		}

		nextLevel := make([]string, 0, len(level)/2)
		for i := 0; i < len(level); i += 2 {
			nextLevel = append(nextLevel, sha256Hex(level[i]+level[i+1]))
		}
		level = nextLevel
	}

	return level[0]
}

func CalculateBlockHash(block Block) string {
	record := fmt.Sprintf(
		"%d|%s|%s|%s",
		block.Index,
		block.Timestamp,
		block.PrevHash,
		block.MerkleRoot,
	)
	return sha256Hex(record)
}

func NewBlock(index int, transactions []string, previousHash string) Block {
	block := Block{
		Index:        index,
		Timestamp:    time.Now().UTC().Format("2006-01-02 15:04:05"),
		Transactions: append([]string(nil), transactions...),
		PrevHash:     previousHash,
	}
	block.MerkleRoot = CalculateMerkleRoot(block.Transactions)
	block.Hash = CalculateBlockHash(block)
	return block
}

func CreateGenesisBlock() Block {
	return NewBlock(0, []string{"Genesis: Initial network state"}, strings.Repeat("0", 64))
}

func ValidateBlock(candidate Block, previous Block) (bool, string) {
	if len(candidate.Transactions) == 0 {
		return false, "Порожній список транзакцій"
	}
	if candidate.Index != previous.Index+1 {
		return false, "Неправильний індекс блоку"
	}
	if candidate.PrevHash != previous.Hash {
		return false, "Невідповідність PrevHash"
	}
	if candidate.MerkleRoot != CalculateMerkleRoot(candidate.Transactions) {
		return false, "Неправильний MerkleRoot (дані транзакцій змінено)"
	}
	if candidate.Hash != CalculateBlockHash(candidate) {
		return false, "Неправильний Hash блоку"
	}
	return true, "OK"
}

func GetQuorum(totalValidators int) int {
	return totalValidators/2 + 1
}

func RunConsensusRound(title string, chain *[]Block, candidate Block, validators []Validator) bool {
	previousBlock := (*chain)[len(*chain)-1]
	quorum := GetQuorum(len(validators))
	votesFor, votesAgainst, notVoted := 0, 0, 0
	errorCounts := make(map[string]int)

	fmt.Printf("\n====================================================================\n")
	fmt.Printf("СЦЕНАРІЙ: %s\n", title)
	fmt.Printf("====================================================================\n")
	fmt.Printf("Кандидат-блок #%d | Транзакцій: %d | PrevHash: %.16s...\n",
		candidate.Index, len(candidate.Transactions), candidate.PrevHash)
	fmt.Printf("MerkleRoot: %.32s... | Hash: %.32s...\n",
		candidate.MerkleRoot, candidate.Hash)
	fmt.Printf("Зареєстровано учасників (N): %d | Необхідний кворум (Q = [N/2]+1): %d\n",
		len(validators), quorum)
	fmt.Println("--------------------------------------------------------------------")

	for _, validator := range validators {
		if !validator.Available {
			notVoted++
			fmt.Printf(" [Валідатор #%d %-10s] НЕДОСТУПНИЙ -> не голосує\n",
				validator.ID, validator.Name)
			continue
		}

		valid, reason := ValidateBlock(candidate, previousBlock)
		if valid {
			votesFor++
			fmt.Printf(" [Валідатор #%d %-10s] Голос: ЗА (перевірка пройдена)\n",
				validator.ID, validator.Name)
		} else {
			votesAgainst++
			errorCounts[reason]++
			fmt.Printf(" [Валідатор #%d %-10s] Голос: ПРОТИ (причина: %s)\n",
				validator.ID, validator.Name, reason)
		}
	}

	fmt.Println("--------------------------------------------------------------------")
	fmt.Printf("ПІДСУМКИ ГОЛОСУВАННЯ: За = %d | Проти = %d | Не голосували = %d (Кворум Q = %d)\n",
		votesFor, votesAgainst, notVoted, quorum)
	if len(errorCounts) > 0 {
		fmt.Print("Виявлені помилки валідації: ")
		for reason, count := range errorCounts {
			fmt.Printf("[%s: %d] ", reason, count)
		}
		fmt.Println()
	}

	if votesFor < quorum {
		fmt.Printf(">>> РІШЕННЯ: ВІДХИЛЕНО (%d < %d). Блок #%d НЕ додано до блокчейну. (Довжина ланцюжка: %d)\n",
			votesFor, quorum, candidate.Index, len(*chain))
		return false
	}

	*chain = append(*chain, candidate)
	fmt.Printf(">>> РІШЕННЯ: КОНСЕНСУС ДОСЯГНУТО (%d >= %d). Блок #%d ДОДАНО до блокчейну! (Довжина ланцюжка: %d)\n",
		votesFor, quorum, candidate.Index, len(*chain))
	return true
}

func makeValidators(total, unavailableCount int) []Validator {
	if unavailableCount < 0 || unavailableCount > total {
		panic("кількість недоступних учасників має бути від 0 до N")
	}

	validators := make([]Validator, total)
	for i := range validators {
		validators[i] = Validator{
			ID:        i + 1,
			Name:      fmt.Sprintf("Node-%d", i+1),
			Available: i < total-unavailableCount,
		}
	}
	return validators
}

type autoCase struct {
	total       int
	unavailable int
	tamperMode  string
}

func runAutomatedExperiments(chain []Block) {
	fmt.Printf("\n====================================================================\n")
	fmt.Println("ІНДИВІДУАЛЬНЕ ДОСЛІДЖЕННЯ: АВТОМАТИЗОВАНІ ЕКСПЕРИМЕНТИ (N = 3..7)")
	fmt.Printf("====================================================================\n")
	fmt.Printf("%-5s | %-8s | %-10s | %-18s | %-6s | %-6s | %-12s\n",
		"Група", "Кворум Q", "Недоступні", "Стан блоку", "За", "Проти", "Результат")
	fmt.Println("-------------------------------------------------------------------------------")

	cases := []autoCase{
		{3, 0, "Коректний"}, {3, 1, "Коректний"}, {3, 2, "Коректний"},
		{4, 1, "Коректний"}, {4, 2, "Коректний"}, {5, 2, "Коректний"},
		{5, 0, "Зміна TX"}, {6, 2, "Коректний"}, {6, 3, "Коректний"},
		{7, 3, "Коректний"}, {7, 4, "Коректний"}, {7, 0, "Хибний PrevHash"},
	}

	previousBlock := chain[len(chain)-1]
	for _, testCase := range cases {
		candidate := NewBlock(previousBlock.Index+1, []string{"AutoTx1", "AutoTx2"}, previousBlock.Hash)
		switch testCase.tamperMode {
		case "Зміна TX":
			candidate.Transactions[0] = "TamperedTx"
		case "Хибний PrevHash":
			candidate.PrevHash = "0000000000_wrong_prev_hash"
		}

		votesFor, votesAgainst := 0, 0
		for _, validator := range makeValidators(testCase.total, testCase.unavailable) {
			if !validator.Available {
				continue
			}
			valid, _ := ValidateBlock(candidate, previousBlock)
			if valid {
				votesFor++
			} else {
				votesAgainst++
			}
		}

		result := "ВІДХИЛЕНО"
		if votesFor >= GetQuorum(testCase.total) {
			result = "ПРИЙНЯТО"
		}
		fmt.Printf("N = %-2d | Q = %-4d | %-10d | %-18s | %-6d | %-6d | %s\n",
			testCase.total, GetQuorum(testCase.total), testCase.unavailable,
			testCase.tamperMode, votesFor, votesAgainst, result)
	}
	fmt.Println("====================================================================")
}

func main() {
	fmt.Println("********************************************************************")
	fmt.Println(" ЛАБОРАТОРНА РОБОТА № 6: ІМПЛЕМЕНТАЦІЯ СПРОЩЕНОГО АЛГОРИТМУ КОНСЕНСУСУ")
	fmt.Println(" Виконав: Сягровський Павло (група СПЗ, ДУІКТ)")
	fmt.Println("********************************************************************")

	genesis := CreateGenesisBlock()
	blockchain := []Block{genesis}
	fmt.Printf("\n[ІНІЦІАЛІЗАЦІЯ] Створено Генезис-блок #0:\n")
	fmt.Printf("  Timestamp : %s\n  MerkleRoot: %s\n  Hash      : %s\n",
		genesis.Timestamp, genesis.MerkleRoot, genesis.Hash)

	block1 := NewBlock(1,
		[]string{"Alice -> Bob: 50 BTC", "Bob -> Charlie: 20 BTC", "Charlie -> Dave: 10 BTC"},
		blockchain[len(blockchain)-1].Hash)
	RunConsensusRound("Експеримент 1. Усі учасники доступні (5 із 5 онлайн, блок коректний)",
		&blockchain, block1, makeValidators(5, 0))

	block2 := NewBlock(2,
		[]string{"Dave -> Eve: 5 BTC", "Eve -> Frank: 2 BTC"},
		blockchain[len(blockchain)-1].Hash)
	RunConsensusRound("Експеримент 2. Один учасник недоступний (4 із 5 онлайн, блок коректний)",
		&blockchain, block2, makeValidators(5, 1))

	block3 := NewBlock(3, []string{"Frank -> Grace: 100 BTC", "Grace -> Heidi: 40 BTC"},
		blockchain[len(blockchain)-1].Hash)
	block3.Transactions[0] = "Frank -> Hacker: 9999 BTC"
	RunConsensusRound("Експеримент 3. Зміна транзакції після формування блоку (порушення MerkleRoot)",
		&blockchain, block3, makeValidators(5, 0))

	block4 := NewBlock(3, []string{"Ivan -> Judy: 15 BTC"}, "bad_prev_hash_00000000000000000000000000000000")
	RunConsensusRound("Експеримент 4. Неправильний хеш попереднього блоку (PrevHash mismatch)",
		&blockchain, block4, makeValidators(5, 0))

	block5 := NewBlock(3, []string{"Kevin -> Laura: 30 BTC"}, blockchain[len(blockchain)-1].Hash)
	RunConsensusRound("Експеримент 5. Недостатньо доступних учасників (лише 2 із 5 онлайн)",
		&blockchain, block5, makeValidators(5, 3))

	block6 := NewBlock(3, []string{}, blockchain[len(blockchain)-1].Hash)
	RunConsensusRound("Експеримент 6. Порожній список транзакцій у блоці-кандидаті",
		&blockchain, block6, makeValidators(5, 0))

	runAutomatedExperiments(blockchain)
}
