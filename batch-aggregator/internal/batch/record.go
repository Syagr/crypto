package batch

import (
	"crypto/ecdsa"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
)

// Record – одиничний запис (операція), який користувач надсилає до off-chain сервісу.
// Варіант 8 (CharityFund): From – адреса донора, To – адреса благодійного проєкту,
// Amount – сума пожертви, Nonce – порядковий номер пожертви донора.
type Record struct {
	From      common.Address `json:"from"`
	To        common.Address `json:"to"`
	Amount    uint64         `json:"amount"`
	Nonce     uint64         `json:"nonce"`
	Signature hexutil.Bytes  `json:"signature"`
}

// Hash повертає keccak256(abi.encode(from, to, amount, nonce)).
// Таке саме кодування використовується у смартконтракті.
func (r Record) Hash() common.Hash {
	return crypto.Keccak256Hash(
		common.LeftPadBytes(r.From.Bytes(), 32),
		common.LeftPadBytes(r.To.Bytes(), 32),
		common.LeftPadBytes(new(big.Int).SetUint64(r.Amount).Bytes(), 32),
		common.LeftPadBytes(new(big.Int).SetUint64(r.Nonce).Bytes(), 32),
	)
}

// Sign підписує запис приватним ключем відправника (EIP-191, personal_sign).
func (r *Record) Sign(key *ecdsa.PrivateKey) error {
	sig, err := crypto.Sign(accounts.TextHash(r.Hash().Bytes()), key)
	if err != nil {
		return err
	}
	r.Signature = sig
	return nil
}

// VerifySignature перевіряє, що запис підписав власник адреси From.
func (r Record) VerifySignature() error {
	if len(r.Signature) != crypto.SignatureLength {
		return errors.New("invalid signature length")
	}
	pub, err := crypto.SigToPub(accounts.TextHash(r.Hash().Bytes()), r.Signature)
	if err != nil {
		return err
	}
	if crypto.PubkeyToAddress(*pub) != r.From {
		return errors.New("signature does not match sender")
	}
	return nil
}
