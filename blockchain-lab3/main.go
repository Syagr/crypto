package main

import (
	// bytes використовується для безпечного порівняння байтів адрес.
	"bytes"
	// ecdsa містить тип приватного ключа, який повертає go-ethereum.
	"crypto/ecdsa"
	// hex потрібен для перетворення публічного ключа у текстовий формат.
	"encoding/hex"
	// json виконує серіалізацію та десеріалізацію даних.
	"encoding/json"
	// errors і fmt створюють та доповнюють повідомлення про помилки.
	"errors"
	"fmt"
	// log виводить критичну помилку та завершує програму.
	"log"
	// strings перевіряє префікс 0x у публічному ключі.
	"strings"

	// common містить допоміжні функції для Ethereum-адрес.
	"github.com/ethereum/go-ethereum/common"
	// crypto містить генерацію ключів і криптографічні функції Ethereum.
	"github.com/ethereum/go-ethereum/crypto"
)

// PublicWalletData описує відкриті дані гаманця.
// Приватний ключ навмисно не входить до цієї структури:
// його не можна передавати або зберігати у відкритому вигляді.
type PublicWalletData struct {
	PublicKey string `json:"public_key"`
	Address   string `json:"address"`
}

// publicWalletData отримує публічну частину гаманця з приватного ключа.
func publicWalletData(privateKey *ecdsa.PrivateKey) (PublicWalletData, error) {
	// Перевіряємо вхідні дані, щоб не отримати помилку під час звернення
	// до полів nil-вказівника.
	if privateKey == nil {
		return PublicWalletData{}, errors.New("private key is nil")
	}

	// FromECDSAPub перетворює публічний ключ у байти.
	// Формат містить префікс 04 та координати X і Y точки кривої.
	publicKeyBytes := crypto.FromECDSAPub(&privateKey.PublicKey)
	if len(publicKeyBytes) == 0 {
		return PublicWalletData{}, errors.New("public key serialization returned no data")
	}

	return PublicWalletData{
		// Додаємо 0x, щоб показати, що значення записане у hexadecimal-форматі.
		PublicKey: "0x" + hex.EncodeToString(publicKeyBytes),
		// Ethereum-адреса обчислюється з публічного ключа через Keccak-256.
		Address: crypto.PubkeyToAddress(privateKey.PublicKey).Hex(),
	}, nil
}

// verifyJSONRoundTrip перевіряє дані після циклу:
// структура Go -> JSON -> структура Go.
func verifyJSONRoundTrip(
	privateKey *ecdsa.PrivateKey,
	original PublicWalletData,
	decoded PublicWalletData,
) error {
	// Перша перевірка: поля до і після JSON повинні бути однаковими.
	if original != decoded {
		return errors.New("public wallet data changed during JSON serialization")
	}

	// Перевіряємо очікуваний формат публічного ключа.
	if !strings.HasPrefix(decoded.PublicKey, "0x") {
		return errors.New("public key must use the 0x-prefixed hexadecimal format")
	}

	// Прибираємо префікс 0x і повертаємо текст публічного ключа у байти.
	publicKeyBytes, err := hex.DecodeString(decoded.PublicKey[2:])
	if err != nil {
		return fmt.Errorf("decode public key: %w", err)
	}

	// Відновлюємо об'єкт публічного ключа з байтового представлення.
	publicKey, err := crypto.UnmarshalPubkey(publicKeyBytes)
	if err != nil {
		return fmt.Errorf("unmarshal public key: %w", err)
	}

	// Перевіряємо, що адреса має коректний Ethereum hexadecimal-формат.
	if !common.IsHexAddress(decoded.Address) {
		return errors.New("address is not a valid Ethereum hexadecimal address")
	}

	// Повторно обчислюємо адресу з публічного ключа,
	// відновленого після десеріалізації.
	derivedAddress := crypto.PubkeyToAddress(*publicKey)
	if !bytes.Equal(derivedAddress.Bytes(), common.HexToAddress(decoded.Address).Bytes()) {
		return errors.New("address does not match the deserialized public key")
	}

	// Фінально порівнюємо адресу після JSON з адресою оригінального гаманця.
	if derivedAddress != crypto.PubkeyToAddress(privateKey.PublicKey) {
		return errors.New("deserialized data does not match the generated wallet")
	}

	return nil
}

func run() error {
	fmt.Println("=== ЛАБОРАТОРНА РОБОТА №3: ГЕНЕРАЦІЯ КЛЮЧІВ ===")

	// GenerateKey створює криптографічно безпечний приватний ключ.
	// На його основі автоматично існує пов'язаний публічний ключ.
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		return fmt.Errorf("generate Ethereum key: %w", err)
	}

	// Отримуємо відкриті дані першого гаманця.
	original, err := publicWalletData(privateKey)
	if err != nil {
		return err
	}

	fmt.Println("\n=== ПЕРША ПАРА КЛЮЧІВ ===")
	fmt.Println("Public key 1:", original.PublicKey)
	fmt.Println("Ethereum address 1:", original.Address)

	// Повторне обчислення має повернути ту саму адресу.
	addressCheck := crypto.PubkeyToAddress(privateKey.PublicKey)
	if addressCheck.Hex() != original.Address {
		return errors.New("repeated address calculation returned a different address")
	}
	fmt.Println("Address verification: OK")

	// Створюємо другий незалежний гаманець для порівняння адрес.
	privateKey2, err := crypto.GenerateKey()
	if err != nil {
		return fmt.Errorf("generate second Ethereum key: %w", err)
	}
	original2, err := publicWalletData(privateKey2)
	if err != nil {
		return err
	}

	fmt.Println("\n=== ДРУГА ПАРА КЛЮЧІВ ===")
	fmt.Println("Ethereum address 2:", original2.Address)
	if original.Address == original2.Address {
		return errors.New("independently generated wallets have the same address")
	}
	fmt.Println("Address difference verification: OK")

	// СЕРІАЛІЗАЦІЯ: перетворюємо структуру у формат JSON.
	// До JSON потрапляють тільки публічний ключ і адреса.
	encoded, err := json.MarshalIndent(original, "", "  ")
	if err != nil {
		return fmt.Errorf("serialize public wallet data: %w", err)
	}

	// ДЕСЕРІАЛІЗАЦІЯ: створюємо структуру та заповнюємо її з JSON.
	var decoded PublicWalletData
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		return fmt.Errorf("deserialize public wallet data: %w", err)
	}

	// Перевіряємо незмінність значень і криптографічну відповідність адреси.
	if err := verifyJSONRoundTrip(privateKey, original, decoded); err != nil {
		return fmt.Errorf("JSON integrity check failed: %w", err)
	}

	fmt.Println("\n=== ІНДИВІДУАЛЬНЕ ЗАВДАННЯ: JSON-СЕРІАЛІЗАЦІЯ ===")
	fmt.Println("Згенерований JSON:")
	fmt.Println(string(encoded))
	fmt.Println("Перевірка після десеріалізації: УСПІШНО")
	fmt.Println("Приватний ключ не серіалізовано та не виведено.")

	return nil
}

func main() {
	// Запускаємо лабораторну роботу і виводимо помилку,
	// якщо якийсь етап завершився невдало.
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
