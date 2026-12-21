#!/usr/bin/env bash
# Focused host conversion checks; no scheduler allocation or GPU context.
set -euo pipefail
cd "$(dirname "$0")/../.."
result_dir=${1:?Pass a fresh results directory}
mkdir "$result_dir"
go_bin=${GO_BIN:-.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go}
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=2
export GOCACHE=${GOCACHE:-/tmp/sk-depir-go-cache} GOFLAGS=-p=2
CGO_ENABLED=0 timeout 29 "$go_bin" test ./encoding/liftrs-shared \
 -run '^TestStreaming(WorkspaceFlushCodec|NativeWorkspace|Borrow)' -count=1 -timeout 20s > "$result_dir/ordinary.log" 2>&1
export CGO_ENABLED=1
timeout 29 "$go_bin" test -tags liftrs_cpp ./encoding/liftrs-cpp \
 -run '^TestField40Codec' -count=1 -timeout 20s > "$result_dir/codec.log" 2>&1
timeout 29 "$go_bin" test -tags liftrs_cpp,liftrs_cuda ./encoding/liftrs-shared \
 -run '^TestStreaming(WorkspaceFlushCodec|CodecClientCPU|NativeWorkspace|Borrow)' \
 -count=1 -timeout 20s > "$result_dir/native.log" 2>&1
timeout 29 "$go_bin" test -tags liftrs_cpp ./encoding/liftrs-shared \
 -run '^$' -bench '^BenchmarkStreamingWorkspaceFlushCodec$' -benchtime=3x \
 -count=1 -timeout 20s > "$result_dir/flush.log" 2>&1
