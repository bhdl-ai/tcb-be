package random

import (
	"math"
	"math/rand/v2"
	"strings"
)

const AlphabetL = "abcdefghijklmnopqrstuvwxyz"
const AlphabetU = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
const Alphabet = AlphabetL + AlphabetU
const Numeric = "0123456789"
const Alphanumeric = Alphabet + Numeric

func String(n int, charset string) string {
	s := strings.Builder{}
	s.Grow(n)
	lCharSet := int64(len(charset))
	idxBits := int64(math.Ceil(math.Log2(float64(lCharSet))))
	idxMask := int64(1<<idxBits - 1)
	idxMax := lCharSet / idxBits
	for i, cache, rem := n-1, rand.Int64(), idxMax; i >= 0; {
		if rem == 0 {
			cache, rem = rand.Int64(), idxMax
		}
		if idx := int(cache & idxMask); idx < len(charset) {
			s.WriteByte(charset[idx])
			i--
		}
		cache >>= idxBits
		rem--
	}
	return s.String()
}
