// Лабораторна робота № 13–14. Серверна інтеграція та взаємодія з блокчейн-мережею.
// Варіант 8: API для відстежування кількості підтверджень транзакції.
//
// Змінні середовища:
//
//	RPC_URL                 адреса Ethereum RPC-вузла (наприклад, http://127.0.0.1:8545)
//	SERVER_PRIVATE_KEY      приватний ключ службового облікового запису (hex, без 0x або з 0x)
//	API_KEY                 ключ автентифікації HTTP-запитів (заголовок X-API-Key)
//	CONFIRMATIONS_REQUIRED  поріг підтверджень для статусу confirmed (за замовчуванням 3)
//	HTTP_ADDR               адреса HTTP-сервера (за замовчуванням :8080)
package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// ---------- Структури запитів і відповідей ----------

// TransferRequest – структура вхідного HTTP-запиту на переказ ETH.
type TransferRequest struct {
	To     string `json:"to"`
	Amount string `json:"amount"` // десятковий рядок, наприклад "0.01" (не float64)
}

type errorResponse struct {
	Error string `json:"error"`
}

// ---------- Сервер ----------

type Server struct {
	client        *ethclient.Client
	chainID       *big.Int
	privateKey    *ecdsa.PrivateKey
	fromAddress   common.Address
	apiKey        string
	confirmations uint64
	nonceMu       sync.Mutex // послідовне формування транзакцій, щоб уникнути конфлікту nonce
}

var (
	hashRe    = regexp.MustCompile(`^0x[0-9a-fA-F]{64}$`)
	weiPerEth = new(big.Int).Exp(big.NewInt(10), big.NewInt(18), nil)
	// максимальна сума одного запиту, що гарантовано вміщується в uint256 (обмеження представлення)
	maxAmountEth = big.NewRat(1_000_000_000, 1)
)

// connectRPC – встановлення з’єднання з Ethereum RPC-вузлом і отримання Chain ID.
func connectRPC(ctx context.Context, url string) (*ethclient.Client, *big.Int, error) {
	client, err := ethclient.DialContext(ctx, url)
	if err != nil {
		return nil, nil, fmt.Errorf("не вдалося підключитися до RPC %s: %w", url, err)
	}
	chainID, err := client.ChainID(ctx)
	if err != nil {
		client.Close()
		return nil, nil, fmt.Errorf("не вдалося отримати Chain ID: %w", err)
	}
	return client, chainID, nil
}

// ethToWei – перевірка суми та точне перетворення ETH у Wei (без float64).
func ethToWei(amount string) (*big.Int, error) {
	amount = strings.TrimSpace(amount)
	if amount == "" {
		return nil, errors.New("поле amount є обов’язковим")
	}
	if !regexp.MustCompile(`^[0-9]+(\.[0-9]+)?$`).MatchString(amount) {
		return nil, errors.New("amount має бути додатним десятковим числом, наприклад \"0.01\"")
	}
	if parts := strings.SplitN(amount, ".", 2); len(parts) == 2 && len(parts[1]) > 18 {
		return nil, errors.New("amount має не більше 18 знаків після коми (1 wei = 10^-18 ETH)")
	}
	r, ok := new(big.Rat).SetString(amount)
	if !ok {
		return nil, errors.New("некоректний формат amount")
	}
	if r.Sign() <= 0 {
		return nil, errors.New("amount має бути більшим за нуль")
	}
	if r.Cmp(maxAmountEth) > 0 {
		return nil, errors.New("amount перевищує допустиму межу")
	}
	wei := new(big.Rat).Mul(r, new(big.Rat).SetInt(weiPerEth))
	if !wei.IsInt() {
		return nil, errors.New("amount не можна точно перетворити у Wei")
	}
	return wei.Num(), nil
}

// requireAPIKey – middleware автентифікації за заголовком X-API-Key.
func (s *Server) requireAPIKey(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")
		if key == "" || subtle.ConstantTimeCompare([]byte(key), []byte(s.apiKey)) != 1 {
			writeJSON(w, http.StatusUnauthorized, errorResponse{"відсутній або неправильний API-ключ (заголовок X-API-Key)"})
			return
		}
		next(w, r)
	}
}

// handleCreateTransaction – POST /api/transactions: формування, підписання та відправлення транзакції.
func (s *Server) handleCreateTransaction(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	var req TransferRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{"некоректний JSON: " + err.Error()})
		return
	}
	req.To = strings.TrimSpace(req.To)
	if req.To == "" {
		writeJSON(w, http.StatusBadRequest, errorResponse{"поле to є обов’язковим"})
		return
	}
	if !common.IsHexAddress(req.To) {
		writeJSON(w, http.StatusBadRequest, errorResponse{"некоректна Ethereum-адреса одержувача"})
		return
	}
	to := common.HexToAddress(req.To)
	if to == (common.Address{}) {
		writeJSON(w, http.StatusBadRequest, errorResponse{"переказ на нульову адресу заборонено"})
		return
	}
	value, err := ethToWei(req.Amount)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()

	s.nonceMu.Lock()
	defer s.nonceMu.Unlock()

	nonce, err := s.client.PendingNonceAt(ctx, s.fromAddress)
	if err != nil { // деякі вузли не надають pending-стану: використовуємо останній блок
		if nonce, err = s.client.NonceAt(ctx, s.fromAddress, nil); err != nil {
			writeJSON(w, http.StatusBadGateway, errorResponse{"не вдалося отримати nonce: " + err.Error()})
			return
		}
	}
	tip, err := s.client.SuggestGasTipCap(ctx)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, errorResponse{"не вдалося отримати пріоритетну комісію: " + err.Error()})
		return
	}
	head, err := s.client.HeaderByNumber(ctx, nil)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, errorResponse{"не вдалося отримати останній блок: " + err.Error()})
		return
	}
	baseFee := head.BaseFee
	if baseFee == nil {
		baseFee = big.NewInt(0)
	}
	feeCap := new(big.Int).Add(new(big.Int).Mul(baseFee, big.NewInt(2)), tip) // запас на зростання base fee
	gasLimit, err := s.client.EstimateGas(ctx, ethereum.CallMsg{From: s.fromAddress, To: &to, Value: value})
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{"не вдалося оцінити газ (можливо, недостатньо коштів): " + err.Error()})
		return
	}

	tx := types.NewTx(&types.DynamicFeeTx{
		ChainID:   s.chainID,
		Nonce:     nonce,
		GasTipCap: tip,
		GasFeeCap: feeCap,
		Gas:       gasLimit,
		To:        &to,
		Value:     value,
	})
	signedTx, err := types.SignTx(tx, types.LatestSignerForChainID(s.chainID), s.privateKey)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{"помилка підписання транзакції: " + err.Error()})
		return
	}
	if err := s.client.SendTransaction(ctx, signedTx); err != nil {
		code := http.StatusBadGateway
		if strings.Contains(strings.ToLower(err.Error()), "insufficient funds") {
			code = http.StatusBadRequest // недостатньо коштів – помилка запиту, а не вузла
		}
		writeJSON(w, code, errorResponse{"вузол відхилив транзакцію: " + err.Error()})
		return
	}
	log.Printf("submitted %s nonce=%d to=%s value=%s wei", signedTx.Hash().Hex(), nonce, to.Hex(), value)
	writeJSON(w, http.StatusAccepted, map[string]any{
		"status":          "submitted",
		"transactionHash": signedTx.Hash().Hex(),
		"from":            s.fromAddress.Hex(),
		"to":              to.Hex(),
		"amount":          strings.TrimSpace(req.Amount),
		"nonce":           nonce,
	})
}

// handleGetTransaction – GET /api/transactions/{hash}: стан транзакції та кількість підтверджень.
func (s *Server) handleGetTransaction(w http.ResponseWriter, r *http.Request) {
	hashStr := r.PathValue("hash")
	if !hashRe.MatchString(hashStr) {
		writeJSON(w, http.StatusBadRequest, errorResponse{"некоректний формат хешу транзакції (очікується 0x + 64 hex-символи)"})
		return
	}
	hash := common.HexToHash(hashStr)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	receipt, err := s.client.TransactionReceipt(ctx, hash)
	if err != nil {
		if !errors.Is(err, ethereum.NotFound) {
			writeJSON(w, http.StatusBadGateway, errorResponse{"помилка звернення до RPC: " + err.Error()})
			return
		}
		// квитанції немає: транзакція або очікує включення, або невідома вузлу
		_, isPending, txErr := s.client.TransactionByHash(ctx, hash)
		if txErr != nil {
			if errors.Is(txErr, ethereum.NotFound) {
				writeJSON(w, http.StatusNotFound, map[string]any{"transactionHash": hash.Hex(), "status": "not_found", "success": nil})
				return
			}
			writeJSON(w, http.StatusBadGateway, errorResponse{"помилка звернення до RPC: " + txErr.Error()})
			return
		}
		_ = isPending
		writeJSON(w, http.StatusOK, map[string]any{
			"transactionHash": hash.Hex(), "status": "pending", "success": nil,
			"confirmations": 0, "requiredConfirmations": s.confirmations,
		})
		return
	}

	latest, err := s.client.BlockNumber(ctx)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, errorResponse{"не вдалося отримати номер останнього блоку: " + err.Error()})
		return
	}
	blockNum := receipt.BlockNumber.Uint64()
	var confirmations uint64
	if latest >= blockNum {
		confirmations = latest - blockNum + 1 // блок із транзакцією рахується як перше підтвердження
	}
	success := receipt.Status == types.ReceiptStatusSuccessful
	status := "failed"
	if success {
		status = "success"
		if confirmations >= s.confirmations {
			status = "confirmed"
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"transactionHash":       hash.Hex(),
		"status":                status,
		"blockNumber":           blockNum,
		"success":               success,
		"confirmations":         confirmations,
		"requiredConfirmations": s.confirmations,
		"gasUsed":               receipt.GasUsed,
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func mustEnv(name string) string {
	v := strings.TrimSpace(os.Getenv(name))
	if v == "" {
		log.Fatalf("не задано змінну середовища %s", name)
	}
	return v
}

// runServer – зчитування конфігурації, підключення до вузла, реєстрація маршрутів і запуск HTTP-сервера.
func runServer() error {
	rpcURL := mustEnv("RPC_URL")
	keyHex := strings.TrimPrefix(mustEnv("SERVER_PRIVATE_KEY"), "0x")
	apiKey := mustEnv("API_KEY")
	required := uint64(3)
	if v := os.Getenv("CONFIRMATIONS_REQUIRED"); v != "" {
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil || n == 0 {
			return fmt.Errorf("CONFIRMATIONS_REQUIRED має бути цілим числом > 0")
		}
		required = n
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, chainID, err := connectRPC(ctx, rpcURL)
	if err != nil {
		return err
	}
	privateKey, err := crypto.HexToECDSA(keyHex)
	if err != nil {
		return fmt.Errorf("некоректний SERVER_PRIVATE_KEY: %w", err)
	}
	from := crypto.PubkeyToAddress(privateKey.PublicKey)
	balance, err := client.BalanceAt(ctx, from, nil)
	if err != nil {
		return fmt.Errorf("не вдалося отримати баланс відправника: %w", err)
	}

	s := &Server{client: client, chainID: chainID, privateKey: privateKey, fromAddress: from, apiKey: apiKey, confirmations: required}

	fmt.Println("Підключення до Ethereum RPC успішне")
	fmt.Println("Chain ID:", chainID)
	fmt.Println("Адреса відправника:", from.Hex())
	fmt.Println("Баланс відправника:", new(big.Rat).SetFrac(balance, weiPerEth).FloatString(6), "ETH")
	fmt.Println("Поріг підтверджень (варіант 8):", required)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/transactions", s.requireAPIKey(s.handleCreateTransaction))
	mux.HandleFunc("GET /api/transactions/{hash}", s.requireAPIKey(s.handleGetTransaction))

	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second}
	fmt.Println("HTTP API запущено на http://localhost" + addr)
	fmt.Println("POST /api/transactions")
	fmt.Println("GET  /api/transactions/{hash}")
	return srv.ListenAndServe()
}

func main() {
	if err := runServer(); err != nil {
		log.Fatal(err)
	}
}
