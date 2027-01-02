package symmetric

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/subtle"

	"github.com/number571/go-peer/pkg/crypto/hashing"
	"github.com/number571/go-peer/pkg/crypto/keybuilder"
	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/encoding"
)

var (
	_ ICipher = &sAESCipher{}
)

const (
	CCipherHeaderSize = CCipherSaltSize + CCipherCTXTagSize
)

const (
	cCipherGCMTagSize = aes.BlockSize
	cCipherNonceSize  = 12
)

const (
	CCipherBlockSize  = aes.BlockSize
	CCipherKeySize    = 32 // 256-bit
	CCipherSaltSize   = 16
	CCipherCTXTagSize = 32 // countering an attack `Invisible Salamanders`
)

var (
	gStaticNonce = []byte("__nonce:gp__")
)

const (
	gStaticInitEncInfo = "__initenc:gp__"
	gStaticEncryptInfo = "__encrypt:gp__"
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
		fHasher: hashing.NewHMACHasher(keyCopy, []byte(gStaticInitEncInfo)),
	}
}

func (p *sAESCipher) EncryptBytes(pMsg []byte) []byte {
	salt := random.NewRandom().GetBytes(CCipherSaltSize)

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF)
	keyBuilder = keyBuilder.WithSalt(salt).WithInfo(gStaticEncryptInfo)

	keys := keyBuilder.Build(p.fKey, CCipherKeySize<<1)
	defer clear(keys)

	encKey := keys[:CCipherKeySize]
	macKey := keys[CCipherKeySize:]

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil
	}

	sealed := gcm.Seal(nil, gStaticNonce, pMsg, salt)
	msgLen := len(pMsg)

	ciphertext := sealed[:msgLen]
	ctxTag := p.computeCTXTag(macKey, salt, ciphertext, sealed[msgLen:])

	res := make([]byte, 0, len(salt)+len(ciphertext)+len(ctxTag))
	res = append(res, salt...)
	res = append(res, ciphertext...)
	res = append(res, ctxTag...)
	return res
}

func (p *sAESCipher) DecryptBytes(pMsg []byte) []byte {
	minLen := CCipherSaltSize + CCipherCTXTagSize
	if len(pMsg) < minLen {
		return nil
	}

	salt := pMsg[:CCipherSaltSize]
	msgLen := len(pMsg)

	ciphertext := pMsg[CCipherSaltSize : msgLen-CCipherCTXTagSize]
	ctxTag := pMsg[msgLen-CCipherCTXTagSize:]

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF)
	keyBuilder = keyBuilder.WithSalt(salt).WithInfo(gStaticEncryptInfo)

	keys := keyBuilder.Build(p.fKey, CCipherKeySize<<1)
	defer clear(keys)

	encKey := keys[:CCipherKeySize]
	macKey := keys[CCipherKeySize:]

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil
	}

	// Decrypt CTR (counter in GCM start with gStaticNonce || 0x00000002)
	var counter [CCipherBlockSize]byte
	copy(counter[:cCipherNonceSize], gStaticNonce)
	counter[CCipherBlockSize-1] = 2

	plaintext := make([]byte, len(ciphertext))
	ctr := cipher.NewCTR(block, counter[:])
	ctr.XORKeyStream(plaintext, ciphertext)

	// Re-Encrypt GCM (extract GCM-TAG)
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil
	}
	reSealed := gcm.Seal(nil, gStaticNonce, plaintext, salt)
	expectedGCMTag := reSealed[len(plaintext):]

	// Check CTX-TAG from got GCM-TAG
	expectedCTXTag := p.computeCTXTag(macKey, salt, ciphertext, expectedGCMTag)
	if subtle.ConstantTimeCompare(ctxTag, expectedCTXTag) != 1 {
		clear(plaintext)
		return nil
	}

	return plaintext
}

func (p *sAESCipher) computeCTXTag(macKey, salt, ciphertext, gcmTag []byte) []byte {
	toHash := make([]byte, 0, cCipherNonceSize+CCipherSaltSize+len(ciphertext)+cCipherGCMTagSize)
	toHash = append(toHash, gStaticNonce...)
	toHash = append(toHash, salt...)
	toHash = append(toHash, ciphertext...)
	toHash = append(toHash, gcmTag...)
	ctxTag := hashing.NewHMACHasher(macKey, toHash).ToBytes()
	return ctxTag[:CCipherCTXTagSize]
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
