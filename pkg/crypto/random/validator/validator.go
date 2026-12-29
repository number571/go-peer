package validator

import (
	"math"
	"math/bits"
)

type sBitRandomnessValidator struct {
	fThreshold float64
}

func NewBitRandomnessValidator(pThreshold float64) IRandomnessValidator {
	return &sBitRandomnessValidator{
		fThreshold: pThreshold,
	}
}

func (p *sBitRandomnessValidator) Validate(pData []byte) (float64, bool) {
	n := len(pData)
	if n == 0 {
		return 0, false
	}

	var (
		ones         int
		highBitBytes int
		runs         = 1
	)

	for i, b := range pData {
		ones += bits.OnesCount8(b)

		if b&0x80 != 0 {
			highBitBytes++
		}

		runs += bits.OnesCount8((b ^ (b >> 1)) & 0x7F)

		if i > 0 {
			prevLSB := pData[i-1] & 1
			currMSB := (b >> 7) & 1
			if prevLSB != currMSB {
				runs++
			}
		}
	}

	totalBits := n * 8
	fTotal := float64(totalBits)
	fOnes := float64(ones)
	fZeros := fTotal - fOnes

	var entropy float64
	if ones > 0 {
		p1 := fOnes / fTotal
		entropy -= p1 * math.Log2(p1)
	}
	if fZeros > 0 {
		p0 := fZeros / fTotal
		entropy -= p0 * math.Log2(p0)
	}

	if n >= 32 && (highBitBytes == 0 || highBitBytes == n) {
		return entropy, false
	}

	pi := fOnes / fTotal
	tau := 2.0 / math.Sqrt(fTotal)
	if math.Abs(pi-0.5) >= tau {
		return entropy, false
	}

	numerator := math.Abs(float64(runs) - 2.0*fTotal*pi*(1.0-pi))
	denominator := 2.0 * math.Sqrt(2.0*fTotal) * pi * (1.0 - pi)
	pValue := math.Erfc(numerator / denominator)

	ok := (pValue >= p.fThreshold) && (entropy > 0.95)
	return entropy, ok
}
