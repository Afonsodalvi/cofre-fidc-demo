package webhook

import (
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/base64"
	"errors"
)

// VerifySettlement checks a settlement notice sent by the settlement bank.
// The bank signs each notice with its ECDSA P-256 key; the public key was
// exchanged once at onboarding and is pinned in configuration.
func VerifySettlement(bankKey *ecdsa.PublicKey, body []byte, signatureB64 string) error {
	sig, err := base64.StdEncoding.DecodeString(signatureB64)
	if err != nil {
		return errors.New("webhook: bad signature encoding")
	}
	digest := sha256.Sum256(body)
	if !ecdsa.VerifyASN1(bankKey, digest[:], sig) {
		return errors.New("webhook: signature does not match")
	}
	return nil
}
