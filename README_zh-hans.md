# tiktoken-go

[![CI](https://github.com/localit-io/tiktoken-go/actions/workflows/go.yml/badge.svg)](https://github.com/localit-io/tiktoken-go/actions/workflows/go.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/localit-io/tiktoken-go.svg)](https://pkg.go.dev/github.com/localit-io/tiktoken-go)
[![License](https://img.shields.io/github/license/localit-io/tiktoken-go)](LICENSE)

[English](./README.md)

适用于 OpenAI 模型的快速 BPE 分词器，是原版 [tiktoken](https://github.com/openai/tiktoken) 的 Go 语言移植版。

- 支持 GPT-5 系列（`gpt-5.1`、`gpt-5.2`、`gpt-5-codex`）、o1、o3、o4-mini、Azure 名称、微调模型以及带日期的版本；
- 对没有分隔的长文本（例如不带空格的中文），编码速度比其所基于的库最高提升 200 倍
  （[基准测试](./doc/benchmark_result.md#long-pieces-heap-based-merge)）；
- 不会缓存下载失败的编码文件；
- 文本中包含未被允许的特殊 token 时，不会丢失或改变文本内容。

Claude 和 Gemini 使用各自的分词器，因此本库对它们只能给出粗略估计。如需更准确的结果，请使用它们的 token 计数 API：[Claude](https://platform.claude.com/docs/en/build-with-claude/token-counting)、[Gemini](https://ai.google.dev/gemini-api/docs/tokens)。对于没有此类 API 的其他提供商，也可以用本库在本地粗略估算。

## 项目来源

本项目源自 [pkoukk/tiktoken-go](https://github.com/pkoukk/tiktoken-go)，自 2025 年 7 月起独立开发。感谢原作者和所有贡献者。

### 从 pkoukk/tiktoken-go 迁移

对大多数项目来说，只需将导入路径从 `github.com/pkoukk/tiktoken-go` 改为 `github.com/localit-io/tiktoken-go`。导出的函数和类型保持不变。文件地址常量的名称不同：例如 `Cl100kBaseURL` 在这里是 `Cl100kBasePath`。`BpeBaseURL` 已移除。

# 用法

## 安装

```bash
go get github.com/localit-io/tiktoken-go
```

## 缓存

Tiktoken-go 和原始的 Tiktoken 库一样，具有相同的缓存机制。

您可以使用环境变量 TIKTOKEN_CACHE_DIR 来设置缓存目录。

一旦设置了该变量，tiktoken-go 将使用该目录来缓存令牌字典。

如果您未设置此环境变量，则 tiktoken-go 将在每次首次初始化编码时下载字典。

## 替代 BPE 加载器

默认情况下，tiktoken-go 会在运行时下载字典，如果您不想使用缓存或每次下载字典，您可以使用替代 BPE 加载器。

只需在调用 `tiktoken.GetEncoding` 或 `tiktoken.EncodingForModel` 之前调用 `tiktoken.SetBpeLoader`。

`BpeLoader` 是一个接口，您可以通过实现此接口来实现自己的 BPE 加载器。

### 离线 BPE 加载器

离线 BPE 加载器从嵌入文件加载 BPE 字典。

由于 BPE 字典的文件较大，不适合包含在本项目中，故此加载器在其他项目中。

如果需要使用，请引用：[tiktoken_loader](https://github.com/pkoukk/tiktoken-go-loader)

## 例子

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

	// 如果你不想在运行时下载字典，你可以使用离线加载器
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

### get token by Model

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

### 计算chat API消息当中的token消耗

这段代码根据[官方示例](https://github.com/openai/openai-cookbook/blob/c57984af4a98bdca7fc46ac461f32e184ee98ad9/examples/How_to_count_tokens_with_tiktoken.ipynb)
编写

编写时间： `2023-06-28`

请注意，消息的token计算方式可能随时会发生改变，以下代码并不一定在将来适用，如果您需要精确的计算，请关注[官方文档](https://developers.openai.com/api/docs/guides/token-counting)。

如果您发现这段代码不再适用，欢迎您提PR或Issue。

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

# available encodings

| Encoding name           | OpenAI models                                                                                          |
|-------------------------|--------------------------------------------------------------------------------------------------------|
| `o200k_base`            | `gpt-4o`, `gpt-4.1`, `gpt-4.5`, `gpt-5`, `o1`, `o3`, `o4-mini`                                         |
| `cl100k_base`           | `gpt-4`, `gpt-3.5-turbo`, `text-embedding-ada-002`, `text-embedding-3-small`, `text-embedding-3-large` |
| `p50k_base`             | Codex models, `text-davinci-002`, `text-davinci-003`                                                   |
| `r50k_base` (or `gpt2`) | GPT-3 models like `davinci`                                                                            |

# available models

| Model name                   | Encoding name |
|------------------------------|---------------|
| o1-*, o3-*, o4-mini-*        | o200k_base    |
| chatgpt-4o-*                 | o200k_base    |
| gpt-5*                       | o200k_base    |
| gpt-4.5-*                    | o200k_base    |
| gpt-4.1-*                    | o200k_base    |
| gpt-4o-*                     | o200k_base    |
| gpt-4o                       | o200k_base    |
| gpt-4                        | cl100k_base   |
| gpt-4-*                      | cl100k_base   |
| gpt-3.5-turbo                | cl100k_base   |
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

# 与官方 [tiktoken](https://github.com/openai/tiktoken) 的对比

## get token by encoding

[测试结果](./doc/test_result.md#encoding-test-result)

## get token by model

[测试结果](./doc/test_result.md#model-test-result)

# Benchmark

使用 `o200k_base` 时，v0.3.0 之前与 v0.3.0 的编码耗时对比：

| 输入                             | v0.3.0 之前 | v0.3.0   | 变化      |
|--------------------------------|-----------|----------|---------|
| 20,000 个连续的 `中`                | 1.339 s   | 6.458 ms | 快 207 倍 |
| 20,000 个连续的 `a`                | 160.1 ms  | 4.121 ms | 快 39 倍  |
| 一个英文句子                         | 9.405 µs  | 9.463 µs | 无变化     |
| [混合文本](./test/test.txt)，607 字节 | 146.0 µs  | 147.6 µs | 慢约 1%   |
| 同一文本重复 1000 次，607 KB           | 146.5 ms  | 147.1 ms | 无变化     |

测试环境：AMD Ryzen 7 5800H，Linux，Go 1.26.1，取 20 次运行的中位数。“无变化”表示没有统计学上的显著差异。

[全部结果](./doc/benchmark_result.md)还包括内存占用、基准测试的运行方法，以及早期与 Python 版 tiktoken 的对比。

# License

[MIT](./LICENSE)
