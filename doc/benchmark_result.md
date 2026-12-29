# Benchmark Result

## Long pieces: heap-based merge

Before encoding, text is split into pieces: words, numbers, runs of spaces or punctuation.
Text without breaks, like Chinese without spaces or `aaaa...`, becomes a single long piece.
Merging a piece used a linear scan for every merge, so a piece of n bytes cost O(n²).
Pieces of 100 bytes or more now keep candidate merges in a min-heap, as openai/tiktoken does in [`_byte_pair_merge_large`](https://github.com/openai/tiktoken/blob/6ec8149812275a88a99dfddb54a60b6d98d75bc2/src/lib.rs#L47-L138), so they cost O(n log n).
Shorter pieces use the old code. Tokens are unchanged.

Ported from [pkoukk/tiktoken-go#79](https://github.com/pkoukk/tiktoken-go/pull/79).

AMD Ryzen 7 5800H, Linux, Go 1.26.1. Median of 20 runs, old and new runs alternating, compared with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat).

| Benchmark | Input | Before | After | Change |
|---|---|---|---|---|
| `BenchmarkEncodingPieces/long_cjk_20000` | 20,000 x `中` | 1.339 s | 6.458 ms | -99.52% |
| `BenchmarkEncodingPieces/long_ascii_20000` | 20,000 x `a` | 160.1 ms | 4.121 ms | -97.43% |
| `BenchmarkEncodingPieces/run_100` | 100 x `a` | 12.04 µs | 11.93 µs | ~ |
| `BenchmarkEncodingPieces/run_99` | 99 x `a` | 11.79 µs | 11.94 µs | ~ |
| `BenchmarkEncodingPieces/sentence` | one English sentence | 9.405 µs | 9.463 µs | ~ |
| `BenchmarkEncoding/607B` | `test/test.txt` | 146.0 µs | 147.6 µs | +1.09% |
| `BenchmarkEncoding/6070B` | 10 x `test/test.txt` | 1.437 ms | 1.446 ms | +0.59% |
| `BenchmarkEncoding/60700B` | 100 x `test/test.txt` | 14.32 ms | 14.38 ms | ~ |
| `BenchmarkEncoding/607000B` | 1000 x `test/test.txt` | 146.5 ms | 147.1 ms | ~ |

`~` means no statistically significant difference.

Pieces of 100 bytes or more use about twice the memory: 100 x `a` takes 6.4 KiB instead of 3.2 KiB, 20,000 x `中` takes 3.3 MiB instead of 1.5 MiB.
Short text may be up to about 1% slower because every piece now goes through an extra dispatch.

## How to run

```bash
go test -run '^$' -bench BenchmarkEncoding -benchmem -count 10 . > new.txt
benchstat old.txt new.txt
```

Run old and new versions alternately on an idle machine, so background load affects both equally.

## Older comparison with Python tiktoken

Measured in the original pkoukk/tiktoken-go with the scripts in [test](../test), and not repeated since then.
Each line of the UDHR text was encoded separately, 100,000 times in total.
Compare only rows from the same date: the machines and texts are different.

| Added | Library | Encoding | Time per line | Machine | Text |
|---|---|---|---|---|---|
| June 2023 | tiktoken-go | `cl100k_base` | 8,795 ns | Apple M1, macOS 13.2 | [UDHR](https://unicode.org/udhr) |
| June 2023 | tiktoken | `cl100k_base` | 8,838 ns | Apple M1, macOS 13.2 | [UDHR](https://unicode.org/udhr) |
| May 2024 | tiktoken-go | `o200k_base` | 108,522 ns | AMD Ryzen 9 5900HS, Ubuntu 22.04 | [UDHR](http://research.ics.aalto.fi/cog/data/udhr/) |
| May 2024 | tiktoken | `o200k_base` | 70,198 ns | AMD Ryzen 9 5900HS, Ubuntu 22.04 | [UDHR](http://research.ics.aalto.fi/cog/data/udhr/) |
| May 2024 | tiktoken-go | `cl100k_base` | 94,502 ns | AMD Ryzen 9 5900HS, Ubuntu 22.04 | [UDHR](http://research.ics.aalto.fi/cog/data/udhr/) |
| May 2024 | tiktoken | `cl100k_base` | 54,642 ns | AMD Ryzen 9 5900HS, Ubuntu 22.04 | [UDHR](http://research.ics.aalto.fi/cog/data/udhr/) |
