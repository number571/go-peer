package layer1

import (
	"github.com/number571/go-peer/pkg/crypto/hashing"
	"github.com/number571/go-peer/pkg/crypto/keybuilder"
	"github.com/number571/go-peer/pkg/crypto/puzzle"
	"github.com/number571/go-peer/pkg/crypto/symmetric"
	"github.com/number571/go-peer/pkg/encoding"
)

const (
	cStaticSalt = "__layer1__"
)

const (
	// IV(nonce+salt) + Proof + AuthTag
	// 16 + 8 + 16 = 40 additional bytes to origin message
	CMessageHeadSize = 0 +
		1*symmetric.CCipherIVSize +
		1*encoding.CSizeUint64 +
		1*symmetric.CCipherBlockSize
)

var (
	_ IMessage = &sMessage{}
)

type sMessage struct {
	fEncd  []byte // E( K1, P || M )
	fHash  []byte // H( M ) (not used in crypto_scheme)
	fBody  []byte // M
	fProof uint64 // P = PoW( HMAC( K2, M ) )
}

func NewMessage(pSett IConstructSettings, pBody []byte) IMessage {
	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).WithSalt([]byte(cStaticSalt))
	keys := keyBuilder.Build([]byte(pSett.GetNetworkKey()), symmetric.CCipherKeySize<<1)

	cipher := symmetric.NewCipher(keys[:symmetric.CCipherKeySize])
	keyProof := keys[symmetric.CCipherKeySize:]

	powPuzzle := puzzle.NewPoWPuzzle(pSett.GetWorkSizeBits())
	toProof := hashing.NewHMACHasher(keyProof, pBody).ToBytes()

	proof := powPuzzle.ProofBytes(toProof, pSett.GetParallel())
	proofBytes := encoding.Uint64ToBytes(proof)

	payload := make([]byte, len(proofBytes)+len(pBody))
	copy(payload[copy(payload, proofBytes[:]):], pBody)

	return &sMessage{
		fEncd:  cipher.EncryptBytes(payload),
		fHash:  hashing.NewHasher(pBody).ToBytes(),
		fBody:  pBody,
		fProof: proof,
	}
}

func LoadMessage(pSett ISettings, pData interface{}) (IMessage, error) {
	var msgBytes []byte

	switch x := pData.(type) {
	case []byte:
		msgBytes = x
	case string:
		msgBytes = encoding.HexDecode(x)
	default:
		return nil, ErrUnknownType
	}

	if len(msgBytes) < CMessageHeadSize {
		return nil, ErrInvalidHeaderSize
	}

	keyBuilder := keybuilder.NewKeyBuilder(keybuilder.HKDF).WithSalt([]byte(cStaticSalt))
	keys := keyBuilder.Build([]byte(pSett.GetNetworkKey()), symmetric.CCipherKeySize<<1)

	cipher := symmetric.NewCipher(keys[:symmetric.CCipherKeySize])
	keyProof := keys[symmetric.CCipherKeySize:]

	dBytes := cipher.DecryptBytes(msgBytes)
	if dBytes == nil {
		return nil, ErrDecryptFailed
	}

	proofBytes := dBytes[:encoding.CSizeUint64]
	body := dBytes[encoding.CSizeUint64:]

	proofArr := [encoding.CSizeUint64]byte{}
	copy(proofArr[:], proofBytes)
	gotProof := encoding.BytesToUint64(proofArr)

	powPuzzle := puzzle.NewPoWPuzzle(pSett.GetWorkSizeBits())
	toProof := hashing.NewHMACHasher(keyProof, body).ToBytes()
	if !powPuzzle.VerifyBytes(toProof, gotProof) {
		return nil, ErrInvalidProofOfWork
	}

	return &sMessage{
		fEncd:  msgBytes,
		fHash:  hashing.NewHasher(body).ToBytes(),
		fBody:  body,
		fProof: gotProof,
	}, nil
}

func (p *sMessage) GetProof() uint64 {
	return p.fProof
}

func (p *sMessage) GetHash() []byte {
	return p.fHash
}

func (p *sMessage) GetBody() []byte {
	return p.fBody
}

func (p *sMessage) ToBytes() []byte {
	return p.fEncd
}

func (p *sMessage) ToString() string {
	return encoding.HexEncode(p.ToBytes())
}
