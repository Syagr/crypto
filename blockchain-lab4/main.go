package main

import (
	"bytes"
	"crypto/ecdsa"
	"errors"
	"fmt"
	"log"

	"github.com/ethereum/go-ethereum/crypto"
)

// InsuranceClaim описує повідомлення, яке підписує клієнт.
type InsuranceClaim struct {
	PolicyNumber string
	Description  string
	Amount       string
}

// FormatMessage створює однозначний текст страхової вимоги.
func (c InsuranceClaim) FormatMessage() string {
	return fmt.Sprintf(
		"Policy: %s | Damage: %s | Amount: %s",
		c.PolicyNumber,
		c.Description,
		c.Amount,
	)
}

func run() error {
	fmt.Println("=== ЛАБОРАТОРНА РОБОТА №4: ЦИФРОВИЙ ПІДПИС ===")

	// Створюємо ключ клієнта. Приватний ключ не виводимо на екран.
	clientPrivateKey, err := crypto.GenerateKey()
	if err != nil {
		return fmt.Errorf("generate client key: %w", err)
	}
	clientPublicKey := clientPrivateKey.Public().(*ecdsa.PublicKey)
	clientPublicKeyBytes := crypto.FromECDSAPub(clientPublicKey)

	// Формуємо страховий випадок і рахуємо його Keccak-256 хеш.
	claim := InsuranceClaim{
		PolicyNumber: "POL-2026-0018",
		Description:  "ДТП: пошкодження переднього бампера та фари",
		Amount:       "45000 UAH",
	}
	message := []byte(claim.FormatMessage())
	hash := crypto.Keccak256Hash(message)

	fmt.Println("\n--- 1. Повідомлення та хеш ---")
	fmt.Println("Повідомлення:", string(message))
	fmt.Printf("Keccak-256: %x\n", hash.Bytes())

	// Підпис створюється приватним ключем клієнта.
	signature, err := crypto.Sign(hash.Bytes(), clientPrivateKey)
	if err != nil {
		return fmt.Errorf("sign message: %w", err)
	}
	if len(signature) != 65 {
		return fmt.Errorf("unexpected signature length: %d", len(signature))
	}

	fmt.Println("\n--- 2. Структура підпису ---")
	fmt.Printf("Підпис (HEX): %x\n", signature)
	fmt.Printf("Загальна довжина: %d байтів\n", len(signature))
	fmt.Printf("R (байти 0-31): %x\n", signature[:32])
	fmt.Printf("S (байти 32-63): %x\n", signature[32:64])
	fmt.Printf("V (байт 64): %d (0x%x)\n", signature[64], signature[64])

	// VerifySignature використовує перші 64 байти: R і S.
	validClient := crypto.VerifySignature(
		clientPublicKeyBytes,
		hash.Bytes(),
		signature[:64],
	)

	// Змінюємо суму. Навіть одна зміна повністю змінює хеш.
	tamperedMessage := []byte(
		"Policy: POL-2026-0018 | Damage: ДТП: пошкодження переднього бампера та фари | Amount: 99000 UAH",
	)
	tamperedHash := crypto.Keccak256Hash(tamperedMessage)
	validTampered := crypto.VerifySignature(
		clientPublicKeyBytes,
		tamperedHash.Bytes(),
		signature[:64],
	)

	// Створюємо ключ страхової компанії для перевірки чужим ключем.
	insurerPrivateKey, err := crypto.GenerateKey()
	if err != nil {
		return fmt.Errorf("generate insurer key: %w", err)
	}
	insurerPublicKeyBytes := crypto.FromECDSAPub(
		insurerPrivateKey.Public().(*ecdsa.PublicKey),
	)
	validInsurer := crypto.VerifySignature(
		insurerPublicKeyBytes,
		hash.Bytes(),
		signature[:64],
	)

	fmt.Println("\n--- 3. Перевірка підпису ---")
	fmt.Println("Ключ клієнта, оригінал:", validClient)
	fmt.Println("Ключ клієнта, змінена сума:", validTampered)
	fmt.Println("Ключ страхової компанії:", validInsurer)

	if !validClient {
		return errors.New("client signature must be valid")
	}
	if validTampered || validInsurer {
		return errors.New("invalid signature verification unexpectedly succeeded")
	}

	// Ecrecover повертає сирі байти відновленого публічного ключа.
	recoveredPublicKeyBytes, err := crypto.Ecrecover(hash.Bytes(), signature)
	if err != nil {
		return fmt.Errorf("recover public key bytes: %w", err)
	}

	// SigToPub повертає структуру *ecdsa.PublicKey.
	recoveredPublicKey, err := crypto.SigToPub(hash.Bytes(), signature)
	if err != nil {
		return fmt.Errorf("recover public key structure: %w", err)
	}

	clientAddress := crypto.PubkeyToAddress(*clientPublicKey)
	recoveredAddress := crypto.PubkeyToAddress(*recoveredPublicKey)

	fmt.Println("\n--- 4. Відновлення публічного ключа ---")
	fmt.Println("Ecrecover збігається з ключем клієнта:",
		bytes.Equal(clientPublicKeyBytes, recoveredPublicKeyBytes))
	fmt.Println("Адреса клієнта:", clientAddress.Hex())
	fmt.Println("Відновлена адреса:", recoveredAddress.Hex())
	fmt.Println("Автентичність підтверджено:", clientAddress == recoveredAddress)

	if !bytes.Equal(clientPublicKeyBytes, recoveredPublicKeyBytes) ||
		clientAddress != recoveredAddress {
		return errors.New("recovered signer does not match the client")
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
