package tiktoken

import (
	"math/rand"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// uncachedTiktoken builds a Tiktoken without adding the encoding to the package
// cache, which TestGetEncoding_ErrorResponseNotCached expects not to hold o200k_base.
func uncachedTiktoken(t *testing.T, name string) *Tiktoken {
	t.Helper()
	req := require.New(t)

	enc, err := initEncoding(name)
	req.NoError(err)
	bpe, err := NewCoreBPE(enc.MergeableRanks, enc.SpecialTokens, enc.PatStr)
	req.NoError(err)
	specialTokensSet := map[string]any{}
	for k := range enc.SpecialTokens {
		specialTokensSet[k] = true
	}
	return NewTiktoken(bpe, enc, specialTokensSet)
}

func TestEncodeSpecialTokensToyVocabulary(t *testing.T) {
	// A one-rune vocabulary keeps the expected tokens independent of BPE files.
	bpe, err := NewCoreBPE(
		map[string]int{"<": 1, "a": 2, "b": 3, ">": 4, "你": 5},
		map[string]int{"<a>": 10, "<b>": 11},
		".",
	)
	require.NoError(t, err)
	enc := NewTiktoken(bpe, nil, nil)

	tests := []struct {
		name    string
		text    string
		allowed []string
		tokens  []int
	}{
		{
			name:    "disallowed before allowed",
			text:    "<a><b>",
			allowed: []string{"<b>"},
			tokens:  []int{1, 2, 4, 11},
		},
		{
			name:    "allowed before disallowed",
			text:    "<b><a>",
			allowed: []string{"<b>"},
			tokens:  []int{11, 1, 2, 4},
		},
		{
			name:    "two disallowed before allowed",
			text:    "<a><a><b>",
			allowed: []string{"<b>"},
			tokens:  []int{1, 2, 4, 1, 2, 4, 11},
		},
		{
			name:    "unicode around markers",
			text:    "你<a><b><a>你<b>",
			allowed: []string{"<b>"},
			tokens:  []int{5, 1, 2, 4, 11, 1, 2, 4, 5, 11},
		},
		{
			name:    "no allowed marker",
			text:    "<a>你<a>",
			allowed: []string{"<b>"},
			tokens:  []int{1, 2, 4, 5, 1, 2, 4},
		},
		{
			name:    "both allowed",
			text:    "<a><b>",
			allowed: []string{"<a>", "<b>"},
			tokens:  []int{10, 11},
		},
	}
	for _, test := range tests {
		t.Run("Check "+test.name, func(t *testing.T) {
			ass := assert.New(t)

			tokens := enc.Encode(test.text, test.allowed, nil)
			ass.Equal(test.tokens, tokens)
			ass.Equal(test.text, enc.Decode(tokens))
		})
	}
}

func TestEncodeSpecialTokensAfterDisallowed(t *testing.T) {
	// these tokens are from the original python code (tiktoken 0.14.0),
	// encode(text, allowed_special=allowed, disallowed_special=())
	tests := []struct {
		encoding string
		text     string
		allowed  []string
		tokens   []int
	}{
		{
			encoding: MODEL_CL100K_BASE,
			text:     "<|fim_prefix|><|endoftext|>",
			allowed:  []string{"<|endoftext|>"},
			tokens:   []int{27, 91, 69, 318, 14301, 91, 29, 100257},
		},
		{
			encoding: MODEL_CL100K_BASE,
			text:     "hello <|fim_prefix|> world <|endoftext|> bye",
			allowed:  []string{"<|endoftext|>"},
			tokens:   []int{15339, 83739, 69, 318, 14301, 91, 29, 1917, 220, 100257, 54141},
		},
		{
			encoding: MODEL_CL100K_BASE,
			text:     "a<|fim_prefix|>b<|fim_suffix|>c<|endoftext|>d",
			allowed:  []string{"<|endoftext|>"},
			tokens: []int{
				64, 27, 91, 69, 318, 14301, 91, 29, 65, 27, 91, 69, 318, 38251, 91, 29, 66, 100257, 67,
			},
		},
		{
			encoding: MODEL_CL100K_BASE,
			text:     "你好<|fim_middle|><|endoftext|><|fim_prefix|>世界<|endoftext|>",
			allowed:  []string{"<|endoftext|>"},
			tokens: []int{
				57668, 53901, 27, 91, 69, 318, 63680, 91, 29, 100257,
				27, 91, 69, 318, 14301, 91, 29, 3574, 244, 98220, 100257,
			},
		},
		{
			encoding: MODEL_CL100K_BASE,
			text:     "😀<|fim_suffix|>😀<|endoftext|>",
			allowed:  []string{"<|endoftext|>"},
			tokens:   []int{76460, 222, 27, 91, 69, 318, 38251, 91, 29, 76460, 222, 100257},
		},
		{
			encoding: MODEL_CL100K_BASE,
			text:     "<|endoftext|><|fim_prefix|><|endoftext|>",
			allowed:  []string{"<|endoftext|>"},
			tokens:   []int{100257, 27, 91, 69, 318, 14301, 91, 29, 100257},
		},
		{
			encoding: MODEL_CL100K_BASE,
			text:     "<|endoftext|><|fim_prefix|>",
			allowed:  []string{"<|endoftext|>"},
			tokens:   []int{100257, 27, 91, 69, 318, 14301, 91, 29},
		},
		{
			encoding: MODEL_CL100K_BASE,
			text:     "x<|fim_prefix|>y",
			allowed:  []string{"<|endoftext|>"},
			tokens:   []int{87, 27, 91, 69, 318, 14301, 91, 29, 88},
		},
		{
			encoding: MODEL_CL100K_BASE,
			text:     "a<|fim_prefix|>b<|endoftext|>c",
			allowed:  []string{"<|endoftext|>", "<|fim_prefix|>"},
			tokens:   []int{64, 100258, 65, 100257, 66},
		},
		{
			encoding: MODEL_O200K_BASE,
			text:     "<|endofprompt|>hi<|endoftext|>",
			allowed:  []string{"<|endoftext|>"},
			tokens:   []int{27, 91, 419, 1440, 82467, 91, 29, 3686, 199999},
		},
		{
			encoding: MODEL_O200K_BASE,
			text:     "привет<|endofprompt|> мир<|endoftext|>!",
			allowed:  []string{"<|endoftext|>"},
			tokens:   []int{9501, 131903, 27, 91, 419, 1440, 82467, 91, 29, 37934, 199999, 0},
		},
	}
	encodings := map[string]*Tiktoken{
		MODEL_CL100K_BASE: uncachedTiktoken(t, MODEL_CL100K_BASE),
		MODEL_O200K_BASE:  uncachedTiktoken(t, MODEL_O200K_BASE),
	}
	for _, test := range tests {
		t.Run("Check text "+test.text, func(t *testing.T) {
			ass := assert.New(t)

			enc := encodings[test.encoding]
			tokens := enc.Encode(test.text, test.allowed, nil)
			ass.Equal(test.tokens, tokens, "%s", test.encoding)
			ass.Equal(test.text, enc.Decode(tokens))
		})
	}
}

func TestEncodeSpecialTokensRoundTrip(t *testing.T) {
	encodings := map[string][]string{
		MODEL_CL100K_BASE: {"<|endoftext|>", "<|fim_prefix|>", "<|fim_middle|>", "<|fim_suffix|>", "<|endofprompt|>"},
		MODEL_O200K_BASE:  {"<|endoftext|>", "<|endofprompt|>"},
	}
	chunks := []string{"hello", " world", "你好", " ", "\n", "123", "<", "|", ">", "é", "😀"}
	for name, specials := range encodings {
		t.Run("Check encoding "+name, func(t *testing.T) {
			ass := assert.New(t)

			enc := uncachedTiktoken(t, name)
			parts := append(append([]string{}, chunks...), specials...)
			random := rand.New(rand.NewSource(1))
			for i := 0; i < 500; i++ {
				var allowed []string
				for _, special := range specials {
					if random.Intn(2) == 0 {
						allowed = append(allowed, special)
					}
				}
				var builder strings.Builder
				for j := 1 + random.Intn(12); j > 0; j-- {
					builder.WriteString(parts[random.Intn(len(parts))])
				}
				text := builder.String()

				tokens := enc.Encode(text, allowed, nil)
				ass.Equal(text, enc.Decode(tokens), "text %q, allowed %v", text, allowed)

				// each allowed marker in the text becomes exactly one special token
				wantSpecial := 0
				for _, special := range allowed {
					wantSpecial += strings.Count(text, special)
				}
				gotSpecial := 0
				for _, token := range tokens {
					if _, ok := enc.bpe.specialTokensDecoder[token]; ok {
						gotSpecial++
					}
				}
				ass.Equal(wantSpecial, gotSpecial, "text %q, allowed %v", text, allowed)
			}
		})
	}
}
