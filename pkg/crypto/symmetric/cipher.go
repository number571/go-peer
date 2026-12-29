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
	cCipherNonceSize     = 12
	cCipherCommitTagSize = 16 // countering an attack `Invisible Salamanders`
	CCipherKeySize       = 32 // 256-bit
)

const (
	CCipherIVSize      = aes.BlockSize
	CCipherBlockSize   = aes.BlockSize
	CCipherAuthTagSize = aes.BlockSize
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
	keyCopy := bytes.Clone(pKey)
	return &sAESCipher{
		fKey:    keyCopy,
		fHasher: hashing.NewHMACHasher(keyCopy, []byte("__cipher__")),
	}
}

func (p *sAESCipher) EncryptBytes(pMsg []byte) []byte {
	salt := random.NewRandom().GetBytes(CCipherIVSize)

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).WithSalt(salt)
	keyMaterial := keyBuilder.Build(p.fKey, CCipherKeySize+cCipherCommitTagSize)

	encKey := keyMaterial[:CCipherKeySize]
	commitTag := keyMaterial[CCipherKeySize:]

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil
	}

	var aad [CCipherIVSize + cCipherCommitTagSize]byte
	copy(aad[:CCipherIVSize], salt)
	copy(aad[CCipherIVSize:], commitTag)

	ciphertext := gcm.Seal(nil, gStaticNonce, pMsg, aad[:])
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
	keyMaterial := keyBuilder.Build(p.fKey, CCipherKeySize+cCipherCommitTagSize)

	encKey := keyMaterial[:CCipherKeySize]
	commitTag := keyMaterial[CCipherKeySize:]

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil
	}

	var aad [CCipherIVSize + cCipherCommitTagSize]byte
	copy(aad[:CCipherIVSize], salt)
	copy(aad[CCipherIVSize:], commitTag)

	plaintext, err := gcm.Open(nil, gStaticNonce, ciphertext, aad[:])
	if err != nil {
		return nil
	}

	return plaintext
}

func (p *sAESCipher) ToBytes() []byte {
	return bytes.Clone(p.fKey)
}

func (p *sAESCipher) ToString() string {
	return encoding.HexEncode(p.fKey)
}

func (p *sAESCipher) GetHasher() hashing.IHasher {
	return p.fHasher
}
