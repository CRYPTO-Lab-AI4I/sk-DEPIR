#!/usr/bin/env bash
# Focused orchestration/ownership checks;not a numerical performance experiment.
set -euo pipefail
cd "$(dirname "$0")/../.."
entry_go=${ENTRY_GO:-go}
if [[ -x .cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go && -z ${ENTRY_GO:-} ]]; then
  entry_go=$PWD/.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go
fi
case ${1:-ordinary} in
  ordinary)
    CGO_ENABLED=0 "$entry_go" test ./encoding/liftrs-shared \
      -run '^TestStreaming(Encoding.*|RangeConfigSelection(Errors)?)$' -count=1 -timeout=20s
    ;;
  native)
    "$entry_go" test -tags liftrs_cpp ./encoding/liftrs-shared \
      -run '^TestStreaming(Encoding.*|RangeConfigSelection(Errors)?)$' -count=1 -timeout=20s
    ;;
  *) printf 'usage: %s [ordinary|native]\n' "$0" >&2; exit 2 ;;
esac
