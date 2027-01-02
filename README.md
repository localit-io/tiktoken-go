# tiktoken-go

[![CI](https://github.com/localit-io/tiktoken-go/actions/workflows/go.yml/badge.svg)](https://github.com/localit-io/tiktoken-go/actions/workflows/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/localit-io/tiktoken-go.svg)](https://pkg.go.dev/github.com/localit-io/tiktoken-go)
[![License](https://img.shields.io/github/license/localit-io/tiktoken-go)](LICENSE)

[简体中文](./README_zh-hans.md)

A fast BPE tokeniser for OpenAI models in Go: a port of the original [tiktoken](https://github.com/openai/tiktoken).

- Supports the GPT-5 family (`gpt-5.1`, `gpt-5.2`, `gpt-5-codex`), o1, o3, o4-mini, Azure names, fine-tuned models and
  dated versions.
- Encodes long text without breaks, such as Chinese without spaces, up to 200x faster than the library it is based on
  ([benchmark](./doc/benchmark_result.md#long-pieces-heap-based-merge)).
- Doesn't cache failed downloads of encoding files.
- Keeps the text intact when it contains special tokens that aren't allowed.

Claude and Gemini use their own tokenizers, so this library gives only a rough estimate for them. For better counts, use
their token counting APIs: [Claude](https://platform.claude.com/docs/en/build-with-claude/token-counting),
[Gemini](https://ai.google.dev/gemini-api/docs/tokens). For other providers without such an API, a local count with this
library can also serve as a rough estimate.

## Origin

This project started from [pkoukk/tiktoken-go](https://github.com/pkoukk/tiktoken-go) and has been developed
independently since July 2025. Thanks to its author and contributors.

### Moving from pkoukk/tiktoken-go

For most projects it is enough to change the import path from `github.com/pkoukk/tiktoken-go` to
`github.com/localit-io/tiktoken-go`. The exported functions and types are the same. The constants with file addresses
have other names: `Cl100kBaseURL` is `Cl100kBasePath` here, and so on. `BpeBaseURL` was removed.

# Usage

## Install

```bash
go get github.com/localit-io/tiktoken-go
```

## Cache

Tiktoken-go has the same cache mechanism as the original Tiktoken library.

You can set the cache directory by using the environment variable TIKTOKEN_CACHE_DIR.

Once this variable is set, tiktoken-go will use this directory to cache the token dictionary.

If you don't set this environment variable, tiktoken-go will download the dictionary each time you initialize an
encoding for the first time.

## Alternative BPE loaders

If you don't want to use cache or download the dictionary each time, you can use alternative BPE loader.

Just call `tiktoken.SetBpeLoader` before calling `tiktoken.GetEncoding` or `tiktoken.EncodingForModel`.

`BpeLoader` is an interface, you can implement your own BPE loader by implementing this interface.

### Offline BPE loader

The offline BPE loader loads the BPE dictionary from embed files, it helps if you don't want to download the dictionary
at runtime.

Due to the size of the BPE dictionary, this loader is in other project.

Include if you require this loader: [tiktoken_loader](https://github.com/pkoukk/tiktoken-go-loader)

## Examples

### Get Token By Encoding

```go
package main

import (
	"fmt"
	"github.com/localit-io/tiktoken-go"
)

func main() {
	text := "Hello, world!"
	encoding := "cl100k_base"

	// if you don't want download dictionary at runtime, you can use offline loader
	// tiktoken.SetBpeLoader(tiktoken_loader.NewOfflineLoader())
	tke, err := tiktoken.GetEncoding(encoding)
	if err != nil {
		err = fmt.Errorf("getEncoding: %v", err)
		return
	}

	// encode
	token := tke.Encode(text, nil, nil)

	//tokens
	fmt.Println((token))
	// num_tokens
	fmt.Println(len(token))
}
```

### Get Token By Model

```go
package main

import (
	"fmt"
	"github.com/localit-io/tiktoken-go"
)

func main() {
	text := "Hello, world!"
	encoding := "gpt-3.5-turbo"

	tkm, err := tiktoken.EncodingForModel(encoding)
	if err != nil {
		err = fmt.Errorf("getEncoding: %v", err)
		return
	}

	// encode
	token := tkm.Encode(text, nil, nil)

	// tokens
	fmt.Println(token)
	// num_tokens
	fmt.Println(len(token))
}
```

### Counting Tokens For Chat API Calls

Below is an example function for counting tokens for messages passed to gpt-3.5-turbo or gpt-4.

The following code was written based
on [openai-cookbook](https://github.com/openai/openai-cookbook/blob/c57984af4a98bdca7fc46ac461f32e184ee98ad9/examples/How_to_count_tokens_with_tiktoken.ipynb)
examples at `Wednesday, 28 June 2023`.

Please note that the token calculation method for the message may change at any time, so this code may not necessarily
be applicable in the future.

If you need accurate calculation, please refer to the
[official documentation](https://developers.openai.com/api/docs/guides/token-counting).

If you find that this code is no longer applicable, please feel free to submit a PR or Issue.

```go
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/localit-io/tiktoken-go"
	"github.com/sashabaranov/go-openai"
)

// OpenAI Cookbook: https://github.com/openai/openai-cookbook/blob/c57984af4a98bdca7fc46ac461f32e184ee98ad9/examples/How_to_count_tokens_with_tiktoken.ipynb
func NumTokensFromMessages(messages []openai.ChatCompletionMessage, model string) (numTokens int) {
	tkm, err := tiktoken.EncodingForModel(model)
	if err != nil {
		err = fmt.Errorf("encoding for model: %v", err)
		log.Println(err)
		return
	}

	var tokensPerMessage, tokensPerName int
	switch model {
	case "gpt-3.5-turbo-0613",
		"gpt-3.5-turbo-16k-0613",
		"gpt-4-0314",
		"gpt-4-32k-0314",
		"gpt-4-0613",
		"gpt-4-32k-0613":
		tokensPerMessage = 3
		tokensPerName = 1
	case "gpt-3.5-turbo-0301":
		tokensPerMessage = 4 // every message follows <|start|>{role/name}\n{content}<|end|>\n
		tokensPerName = -1   // if there's a name, the role is omitted
	default:
		if strings.Contains(model, "gpt-3.5-turbo") {
			log.Println("warning: gpt-3.5-turbo may update over time. Returning num tokens assuming gpt-3.5-turbo-0613.")
			return NumTokensFromMessages(messages, "gpt-3.5-turbo-0613")
		} else if strings.Contains(model, "gpt-4") {
			log.Println("warning: gpt-4 may update over time. Returning num tokens assuming gpt-4-0613.")
			return NumTokensFromMessages(messages, "gpt-4-0613")
		}

		err = fmt.Errorf("num_tokens_from_messages() is not implemented for model %s. See https://github.com/openai/openai-python/blob/v0.28.1/chatml.md for information on how messages are converted to tokens.", model)
		log.Println(err)
		return
	}

	for _, message := range messages {
		numTokens += tokensPerMessage
		numTokens += len(tkm.Encode(message.Content, nil, nil))
		numTokens += len(tkm.Encode(message.Role, nil, nil))
		numTokens += len(tkm.Encode(message.Name, nil, nil))
		if message.Name != "" {
			numTokens += tokensPerName
		}
	}
	numTokens += 3 // every reply is primed with <|start|>assistant<|message|>
	return numTokens
}

```

# Available Encodings

| Encoding name           | OpenAI models                                                                                          |
|-------------------------|--------------------------------------------------------------------------------------------------------|
| `o200k_base`            | `gpt-4o`, `gpt-4.1`, `gpt-4.5`, `gpt-5`, `o1`, `o3`, `o4-mini`                                         |
| `cl100k_base`           | `gpt-4`, `gpt-3.5-turbo`, `text-embedding-ada-002`, `text-embedding-3-small`, `text-embedding-3-large` |
| `p50k_base`             | Codex models, `text-davinci-002`, `text-davinci-003`                                                   |
| `r50k_base` (or `gpt2`) | GPT-3 models like `davinci`                                                                            |

# Available Models

| Model name                   | Encoding name |
|------------------------------|---------------|
| o1-*, o3-*, o4-mini-*        | o200k_base    |
| chatgpt-4o-*                 | o200k_base    |
| gpt-5*                       | o200k_base    |
| gpt-4.5-*                    | o200k_base    |
| gpt-4.1-*                    | o200k_base    |
| gpt-4o-*                     | o200k_base    |
| gpt-4-*                      | cl100k_base   |
| gpt-3.5-turbo-*              | cl100k_base   |
| gpt-35-turbo-*               | cl100k_base   |
| ft:gpt-4o*, ft:gpt-4.1*      | o200k_base    |
| ft:gpt-4*, ft:gpt-3.5-turbo* | cl100k_base   |
| ft:davinci-002*              | cl100k_base   |
| ft:babbage-002*              | cl100k_base   |
| ft:o4-mini*                  | o200k_base    |
| o1, o3, o4-mini              | o200k_base    |
| gpt-4.5, gpt-4.1             | o200k_base    |
| gpt-3.5, gpt-35-turbo        | cl100k_base   |
| davinci-002, babbage-002     | cl100k_base   |
| gpt-4o                       | o200k_base    |
| gpt-4                        | cl100k_base   |
| gpt-3.5-turbo                | cl100k_base   |
| text-davinci-003             | p50k_base     |
| text-davinci-002             | p50k_base     |
| text-davinci-001             | r50k_base     |
| text-curie-001               | r50k_base     |
| text-babbage-001             | r50k_base     |
| text-ada-001                 | r50k_base     |
| davinci                      | r50k_base     |
| curie                        | r50k_base     |
| babbage                      | r50k_base     |
| ada                          | r50k_base     |
| code-davinci-002             | p50k_base     |
| code-davinci-001             | p50k_base     |
| code-cushman-002             | p50k_base     |
| code-cushman-001             | p50k_base     |
| davinci-codex                | p50k_base     |
| cushman-codex                | p50k_base     |
| text-davinci-edit-001        | p50k_edit     |
| code-davinci-edit-001        | p50k_edit     |
| text-embedding-ada-002       | cl100k_base   |
| text-embedding-3-small       | cl100k_base   |
| text-embedding-3-large       | cl100k_base   |
| text-similarity-davinci-001  | r50k_base     |
| text-similarity-curie-001    | r50k_base     |
| text-similarity-babbage-001  | r50k_base     |
| text-similarity-ada-001      | r50k_base     |
| text-search-davinci-doc-001  | r50k_base     |
| text-search-curie-doc-001    | r50k_base     |
| text-search-babbage-doc-001  | r50k_base     |
| text-search-ada-doc-001      | r50k_base     |
| code-search-babbage-code-001 | r50k_base     |
| code-search-ada-code-001     | r50k_base     |
| gpt2                         | gpt2          |

# Test

> you can run test in [test](./test) folder

## compare with original [tiktoken](https://github.com/openai/tiktoken)

## get token by encoding

[result](./doc/test_result.md#encoding-test-result)

## get token by model

[result](./doc/test_result.md#model-test-result)

# Benchmark

Encoding time with `o200k_base` before and since v0.3.0:

| Input                                    | Before v0.3.0 | v0.3.0   | Change          |
|------------------------------------------|---------------|----------|-----------------|
| 20,000 x `中` without breaks              | 1.339 s       | 6.458 ms | 207x faster     |
| 20,000 x `a` without breaks              | 160.1 ms      | 4.121 ms | 39x faster      |
| One English sentence                     | 9.405 µs      | 9.463 µs | no change       |
| [Mixed text](./test/test.txt), 607 bytes | 146.0 µs      | 147.6 µs | about 1% slower |
| The same text x 1000, 607 KB             | 146.5 ms      | 147.1 ms | no change       |

AMD Ryzen 7 5800H, Linux, Go 1.26.1, median of 20 runs. "No change" means no statistically significant difference.

See [all results](./doc/benchmark_result.md), including memory use, how to run the benchmarks and an older comparison
with Python tiktoken.

# Contributing

Contributions are always welcome!  We appreciate bug reports, feature requests, improvements, and any other help that
makes this library better.

For details on how to get started, check out our [contributing guide](CONTRIBUTING.md).

# License

[MIT](./LICENSE)
