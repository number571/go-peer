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
	CCipherBlockSize  = aes.BlockSize
	CCipherKeySize    = 32 // 256-bit
	CCipherSaltSize   = 16
	CCipherCTXTagSize = 32
	CCipherHeaderSize = CCipherSaltSize + CCipherCTXTagSize
)

const (
	gStaticInitEncInfo = "__initenc:gp__"
	gStaticEncryptInfo = "__encrypt:gp__"
	gStaticSIVDomain   = "__sivtag:gp__"
)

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

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).
		WithSalt(salt).
		WithInfo(gStaticEncryptInfo)

	keys := keyBuilder.Build(p.fKey, CCipherKeySize<<1)
	defer clear(keys)

	encKey := keys[:CCipherKeySize]
	macKey := keys[CCipherKeySize:]

	sivTag := p.computeSIVTag(macKey, salt, pMsg)
	sivIV := sivTag[:CCipherBlockSize]

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil
	}

	ciphertext := make([]byte, len(pMsg))
	ctr := cipher.NewCTR(block, sivIV)
	ctr.XORKeyStream(ciphertext, pMsg)

	res := make([]byte, 0, CCipherHeaderSize+len(ciphertext))
	res = append(res, salt...)
	res = append(res, ciphertext...)
	res = append(res, sivTag...)
	return res
}

func (p *sAESCipher) DecryptBytes(pMsg []byte) []byte {
	msgLen := len(pMsg)
	if msgLen < CCipherHeaderSize {
		return nil
	}

	salt := pMsg[:CCipherSaltSize]
	ciphertext := pMsg[CCipherSaltSize : msgLen-CCipherCTXTagSize]
	sivTag := pMsg[msgLen-CCipherCTXTagSize:]

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).
		WithSalt(salt).
		WithInfo(gStaticEncryptInfo)

	keys := keyBuilder.Build(p.fKey, CCipherKeySize<<1)
	defer clear(keys)

	encKey := keys[:CCipherKeySize]
	macKey := keys[CCipherKeySize:]

	block, err := aes.NewCipher(encKey)
	if err != nil {
		return nil
	}

	sivIV := sivTag[:CCipherBlockSize]
	plaintext := make([]byte, len(ciphertext))
	ctr := cipher.NewCTR(block, sivIV)
	ctr.XORKeyStream(plaintext, ciphertext)

	expectedSIVTag := p.computeSIVTag(macKey, salt, plaintext)
	if subtle.ConstantTimeCompare(sivTag, expectedSIVTag) != 1 {
		clear(plaintext)
		return nil
	}

	return plaintext
}

func (p *sAESCipher) computeSIVTag(macKey, salt, plaintext []byte) []byte {
	toHash := make([]byte, 0, len(gStaticSIVDomain)+CCipherSaltSize+len(plaintext))
	toHash = append(toHash, gStaticSIVDomain...)
	toHash = append(toHash, salt...)
	toHash = append(toHash, plaintext...)
	defer clear(toHash)

	sivTag := hashing.NewHMACHasher(macKey, toHash).ToBytes()
	return sivTag[:CCipherCTXTagSize]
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
