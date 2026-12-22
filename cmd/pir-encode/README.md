# Local-file encoding command

`pir-encode` wraps the local mathematical streaming API using an explicit JSON
recipe. Code,message and workspace are local files. It supports CPU and optional
CUDA execution,planning and recovery of a **completed** output. The generic
remote-range/upload application entry is instead
[`RunStreamingEncoding`](../../docs/streaming-client.md#single-selection-and-encoding-entry-point).
Neither path here applies secret permutation/masking or claims production security.

```sh
CGO_ENABLED=1 go build -tags liftrs_cpp -o pir-encode ./cmd/pir-encode
./pir-encode -config /absolute/recipe.json -dry-run
./pir-encode -config /absolute/recipe.json
# Completed publication only;not an unfinished transform restart:
./pir-encode -config /absolute/recipe.json -resume
```

A recipe has `version:1`,`memory_mode:"disk-stream"`,`files` and `options`.
[Recipe schema,examples and flags](../../docs/streaming-client.md) explain trusted
code digests,source revision,limits,packed input format and fresh destination.
Relative paths resolve beside the recipe. A revision-injected build must agree
with the recipe's revision. Dry-run reads unverified header/size metadata and
plans;it does not verify the full code identity or execute a backend.

CPU builds use `liftrs_cpp,cgo`;CUDA builds add `liftrs_cuda` and require an
explicit trusted plugin/device/cap. Native field/vector conversion,CPU arithmetic,
GPU blocks,byte/native temporary storage,transpose readers and RAM-cache settings
stay explicit in options/flags. Public API defaults were not changed by source
organization. `-h` lists flags. Faster fitting validated alternatives remain
available;memory-saving trade-offs are documented rather than silently selected.

The[maintained config generator](../../tools/encoding_config/README.md) emits
**range-client** portfolios,not this local recipe format. Use each with its
matching API. [Implementation ownership and boundaries](../../docs/implementation.md),
[measured results and pending s18 jobs](../../docs/encoding-status.md).
