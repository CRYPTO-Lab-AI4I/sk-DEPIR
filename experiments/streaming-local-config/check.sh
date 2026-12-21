#!/usr/bin/env bash
# Metadata-only policy checks. No numerical encoding, GPU access or scheduler job.
set -euo pipefail
cd "$(dirname "$0")/../.."
result_dir=${1:?Pass a fresh result directory}
result_dir=$(python3 -c 'from pathlib import Path; import sys; print(Path(sys.argv[1]).resolve())' "$result_dir")
cpu_workers=${2:-4}
go_bin=${GO_BIN:-.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go}
mkdir "$result_dir"
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOMAXPROCS=2
export GOCACHE=${GOCACHE:-/tmp/sk-depir-go-cache} GOFLAGS=-p=2 CGO_ENABLED=0
python3 -B -m unittest discover -s experiments/streaming-local-config -p test_build.py > "$result_dir/python.log" 2>&1
for field_degree in 17 18; do
  if [[ $field_degree == 17 ]]; then disk_gib=80; else disk_gib=384; fi
  for storage_state in warm advised-eviction; do
    scenario_dir="$result_dir/s${field_degree}-${storage_state}"
    mkdir "$scenario_dir"
    python3 -B experiments/streaming-local-config/build.py --s "$field_degree" \
      --ram-gib 128 --disk-gib "$disk_gib" --backend both --cuda-path /trusted/plugin.so \
      --cpu-workers "$cpu_workers" \
      --storage-state "$storage_state" --output "$scenario_dir/configs" > "$scenario_dir/generation.log"
    PIR_LOCAL_CONFIG_TEST_DIR="$scenario_dir/configs" \
      PIR_LOCAL_CONFIG_SELECTION_OUT="$scenario_dir/selection.json" \
      timeout 29 "$go_bin" test ./encoding/liftrs-shared \
      -run '^TestStreaming(LocalConfig|RangeSerializedCacheModel|SerializedCacheReadLedger|RangeModel|Encoding)' \
      -count=1 -timeout 20s > "$scenario_dir/selection.log" 2>&1
  done
done
