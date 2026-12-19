package kyc

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
)

// Dossier is the investor KYC file: identity document, proof of address,
// income statement and suitability answers.
type Dossier struct {
	InvestorID string `json:"investor_id"`
	FullName   string `json:"full_name"`
	TaxID      string `json:"tax_id"`
	Documents  []byte `json:"documents"`
}

// SealForManager encrypts a dossier for the fund manager. The nightly job
// uploads the result to the manager's storage bucket, where it is kept.
func SealForManager(d Dossier, managerPublicKeyPEM []byte) ([]byte, error) {
	block, _ := pem.Decode(managerPublicKeyPEM)
	if block == nil {
		return nil, errors.New("kyc: invalid manager key")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	pub, ok := parsed.(*rsa.PublicKey)
	if !ok || pub.N.BitLen() < 2048 {
		return nil, errors.New("kyc: manager key must be RSA-2048 or larger")
	}

	plain, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	blockCipher, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(blockCipher)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	payload := gcm.Seal(nonce, nonce, plain, nil)

	// The AES key is wrapped with the manager's RSA public key.
	wrapped, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, pub, key, nil)
	if err != nil {
		return nil, err
	}
	return json.Marshal(map[string][]byte{"key": wrapped, "payload": payload})
}
