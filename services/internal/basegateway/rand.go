package basegateway

import (
	cryptorand "crypto/rand"
	mathrand "math/rand/v2"

	"github.com/krhubert/goclean/services/internal/baseusecase"
)

// RandCrypto provides cryptographically secure random number generator.
type RandCrypto struct{}

var _ baseusecase.Rand = RandCrypto{}

// NewRandCrypto returns a [cryptorand.Reader] based random number generator.
func NewRandCrypto() RandCrypto {
	return RandCrypto{}
}

func (RandCrypto) Read(b []byte) (n int, err error) {
	return cryptorand.Read(b)
}

// RandChaCha8 provides a ChaCha8-based random number generator.
//
// It can be used as a faster non-secure alternative to CryptoRandom
// for things like public IDs, random load balancing, etc.
//
// For more docs see: https://go.dev/blog/chacha8rand
type RandChaCha8 struct {
	chacha8 *mathrand.ChaCha8
}

var _ baseusecase.Rand = RandChaCha8{}

// NewRandChaCha8 returns a [mathrand.NewChaCha8] based random number generator.
func NewRandChaCha8() RandChaCha8 {
	var seed [32]byte
	for i := range len(seed) {
		seed[i] = mathrand.N(byte(255))
	}

	return RandChaCha8{
		chacha8: mathrand.NewChaCha8(seed),
	}
}

func (r RandChaCha8) Read(b []byte) (n int, err error) {
	return r.chacha8.Read(b)
}
