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
	cCipherNonceSize = 12
)

const (
	CCipherIVSize      = aes.BlockSize
	CCipherBlockSize   = aes.BlockSize
	CCipherAuthTagSize = aes.BlockSize
	CCipherKeySize     = 32 // 256-bit
)

var (
	gStaticNonce = []byte("__nonce:gp__")
)

func init() {
	if len(gStaticNonce) != cCipherNonceSize {
		panic("cipher: len(static_nonce) != nonce_size")
	}
}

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
	salt := random.NewRandom().GetBytes(CCipherIVSize)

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

	ciphertext := gcm.Seal(nil, gStaticNonce, pMsg, salt)
	return bytes.Join([][]byte{salt, ciphertext}, []byte{})
}

func (p *sAESCipher) DecryptBytes(pMsg []byte) []byte {
	if len(pMsg) < CCipherIVSize+CCipherAuthTagSize {
		return nil
	}

	var (
		salt       = pMsg[:CCipherIVSize]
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

	plaintext, err := gcm.Open(nil, gStaticNonce, ciphertext, salt)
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
