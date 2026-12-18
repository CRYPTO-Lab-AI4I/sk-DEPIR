#!/usr/bin/env python3
"""Verify paired worker execution, frozen source/plugin/payloads and profiles."""
from pathlib import Path
import hashlib
import json
import runpy

HERE = Path(__file__).resolve().parent
if __name__ == '__main__':
    receipt = json.loads((HERE / 'submission.json').read_text())
    out = HERE / 'runs' / receipt['name']
    result = json.loads((out / 'results.json').read_text())
    suite = runpy.run_path(str(HERE / 'run.py'))
    suite['verify'](result['cases'])
    for mode in ('serial', 'candidate', 'dual'):
        version = result['versions'][mode]
        for path, digest in ((version['binary_path'], version['binary_sha256']),
                             (version['library']['path'], version['library']['sha256'])):
            assert hashlib.sha256(Path(path).read_bytes()).hexdigest() == digest
        assert (out / mode / 'cpu.pprof').stat().st_size > 0
        assert version['runtime_cpu_arithmetic'] == 'clmul'
    shared = runpy.run_path(str(HERE.parents[1] / 'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    shared.__globals__.update(HERE=HERE, summarize=suite['summarize'])
    shared(limitations='Matched1/4/2-worker union/clmul coefficient operators with actual byte I/O/cache/fsync;fixed-order warm HPC storage,not full encoding/statistical bounds. Existing native codec extra validation/cgo/call-counter cost included. No public/default/forecast promotion.')
