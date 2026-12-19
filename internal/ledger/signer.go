package ledger

import (
	"crypto/ecdsa"
	"errors"
	"math/big"
	"os"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
)

// Issuer signs mint, burn and transfer transactions for the fund's quota
// token. The same issuer key holds the MINTER role in every series contract.
type Issuer struct {
	key     *ecdsa.PrivateKey
	chainID *big.Int
}

// LoadIssuer reads the issuer key (secp256k1, hex) from the environment.
func LoadIssuer(chainID int64) (*Issuer, error) {
	hexKey := os.Getenv("ISSUER_PRIVATE_KEY")
	if hexKey == "" {
		return nil, errors.New("ledger: ISSUER_PRIVATE_KEY not set")
	}
	key, err := crypto.HexToECDSA(hexKey)
	if err != nil {
		return nil, err
	}
	return &Issuer{key: key, chainID: big.NewInt(chainID)}, nil
}

// Sign signs a transaction for the quota token contract.
func (i *Issuer) Sign(tx *types.Transaction) (*types.Transaction, error) {
	return types.SignTx(tx, types.LatestSignerForChainID(i.chainID), i.key)
}
