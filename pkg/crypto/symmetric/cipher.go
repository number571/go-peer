package symmetric

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"

	"github.com/number571/go-peer/pkg/crypto/hashing"
	"github.com/number571/go-peer/pkg/crypto/keybuilder"
	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/encoding"
)

var (
	_ ICipher = &sAESCipher{}
)

const (
	cCipherSaltSize  = 4
	cCipherNonceSize = 12
)

const (
	CCipherIVSize      = cCipherNonceSize + cCipherSaltSize
	CCipherBlockSize   = aes.BlockSize
	CCipherAuthTagSize = aes.BlockSize
	CCipherKeySize     = 32 // 256-bit
)

type sAESCipher struct {
	fKey    []byte
	fHasher hashing.IHasher
}

func NewCipher(pKey []byte) ICipher {
	return &sAESCipher{
		fKey:    pKey,
		fHasher: hashing.NewHMACHasher(pKey, []byte("__cipher__")),
	}
}

func (p *sAESCipher) EncryptBytes(pMsg []byte) []byte {
	salt := random.NewRandom().GetBytes(cCipherSaltSize)

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).WithSalt(salt)
	key := keyBuilder.Build(p.fKey, CCipherKeySize)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil
	}

	nonce := random.NewRandom().GetBytes(uint64(gcm.NonceSize())) //nolint:gosec
	iv := bytes.Join([][]byte{salt, nonce}, []byte{})

	ciphertext := gcm.Seal(nil, nonce, pMsg, iv)
	return bytes.Join([][]byte{iv, ciphertext}, []byte{})
}

func (p *sAESCipher) DecryptBytes(pMsg []byte) []byte {
	if len(pMsg) < CCipherIVSize+CCipherAuthTagSize {
		return nil
	}

	var (
		salt       = pMsg[:cCipherSaltSize]
		nonce      = pMsg[cCipherSaltSize:CCipherIVSize]
		ciphertext = pMsg[CCipherIVSize:]
	)

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).WithSalt(salt)
	key := keyBuilder.Build(p.fKey, CCipherKeySize)

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil
	}

	iv := bytes.Join([][]byte{salt, nonce}, []byte{})
	plaintext, err := gcm.Open(nil, nonce, ciphertext, iv)
	if err != nil {
		return nil
	}

	return plaintext
}

func (p *sAESCipher) ToBytes() []byte {
	return p.fKey
}

func (p *sAESCipher) ToString() string {
	return encoding.HexEncode(p.fKey)
}

func (p *sAESCipher) GetHasher() hashing.IHasher {
	return p.fHasher
}
