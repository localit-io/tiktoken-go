package tiktoken

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

const TEST_FILE = "test/test.txt"

func ReadTestFile() ([]byte, error) {
	// open and read TEST_FILE
	return os.ReadFile(TEST_FILE)
}

// go test -run '^$' -bench BenchmarkEncoding .

func BenchmarkEncoding(b *testing.B) {
	fileContent, err := ReadTestFile()
	if err != nil {
		b.Fatal(err)
	}

	tkm, err := EncodingForModel("gpt-4o")
	if err != nil {
		b.Fatal(err)
	}

	for _, repeats := range []int{1, 10, 100, 1000} {
		text := strings.Repeat(string(fileContent), repeats)
		b.Run(fmt.Sprintf("%dB", len(text)), func(b *testing.B) {
			b.SetBytes(int64(len(text)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				tkm.Encode(text, nil, nil)
			}
		})
	}
}

// BenchmarkEncodingPieces measures how the length of a single pre-tokenizer piece affects encoding.
func BenchmarkEncodingPieces(b *testing.B) {
	tkm, err := GetEncoding(MODEL_CL100K_BASE)
	if err != nil {
		b.Fatal(err)
	}

	benchmarks := []struct {
		name string
		text string
	}{
		{"sentence", "The quick brown fox jumps over the lazy dog. "}, // only short pieces
		{"run_99", strings.Repeat("a", 99)},
		{"run_100", strings.Repeat("a", 100)},
		{"long_ascii_20000", strings.Repeat("a", 20000)},
		{"long_cjk_20000", strings.Repeat("中", 20000)}, // 3 bytes per rune
	}
	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			b.SetBytes(int64(len(bm.text)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				tkm.EncodeOrdinary(bm.text)
			}
		})
	}
}
