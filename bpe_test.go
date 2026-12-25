package tiktoken

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// uncachedBPE builds an encoding without adding it to the package cache, which
// TestGetEncoding_ErrorResponseNotCached expects not to hold o200k_base.
func uncachedBPE(t *testing.T, name string) *CoreBPE {
	t.Helper()
	req := require.New(t)

	enc, err := initEncoding(name)
	req.NoError(err)
	bpe, err := NewCoreBPE(enc.MergeableRanks, enc.SpecialTokens, enc.PatStr)
	req.NoError(err)
	return bpe
}

func TestBytePairMergeLargeMatchesScan(t *testing.T) {
	units := []string{"a", "ab", " ", "-", "1", "中", "😀", "é", "\n", "the ", "ing"}
	span := func(start, end int) [2]int { return [2]int{start, end} }
	for _, name := range []string{MODEL_CL100K_BASE, MODEL_O200K_BASE} {
		t.Run("Check encoding "+name, func(t *testing.T) {
			ass := assert.New(t)

			ranks := uncachedBPE(t, name).encoder
			random := rand.New(rand.NewSource(1))
			for i := 0; i < 300; i++ {
				length := 2 + random.Intn(3000)
				var piece strings.Builder
				for piece.Len() < length {
					piece.WriteString(strings.Repeat(units[random.Intn(len(units))], 1+random.Intn(8)))
				}
				raw := []byte(piece.String())
				ass.Equal(bytePairMergeScan(raw, ranks, span), bytePairMergeLarge(raw, ranks, span), "piece %q", piece.String())
			}
		})
	}
}

func TestEncodeLongPiece(t *testing.T) {
	// these counts are from the original python code
	tests := []struct {
		unit   string
		repeat int
		cl100k int
		o200k  int
	}{
		{"a", 1000, 125, 125},
		{" ", 1000, 9, 9},
		{"中", 500, 500, 500},
		{"-", 1000, 16, 16},
		{"ab", 600, 600, 300},
		{"😀", 300, 600, 300},
	}
	cl100k, o200k := uncachedBPE(t, MODEL_CL100K_BASE), uncachedBPE(t, MODEL_O200K_BASE)
	for _, test := range tests {
		t.Run("Check unit "+test.unit, func(t *testing.T) {
			ass := assert.New(t)

			text := strings.Repeat(test.unit, test.repeat)
			ass.Len(cl100k.encodeOrdinaryNative(text), test.cl100k, "cl100k_base %d × %q", test.repeat, test.unit)
			ass.Len(o200k.encodeOrdinaryNative(text), test.o200k, "o200k_base %d × %q", test.repeat, test.unit)
		})
	}
}
