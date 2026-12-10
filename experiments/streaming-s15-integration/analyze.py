#!/usr/bin/env python3
"""Verify full source/plugin/cache/CLI/commit/recovery evidence for both cases."""
from pathlib import Path
import hashlib
import json
import runpy
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]

if __name__ == '__main__':
    r = json.loads((HERE / 'runs/paired-01/results.json').read_text())
    study = runpy.run_path(str(HERE / 'run.py'))
    assert r['baseline_revision'] == study['BASELINE']
    snapshot = runpy.run_path(str(ROOT / 'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temporary:
        assert snapshot(r['baseline_revision'], Path(temporary)) == r['baseline_source_sha256']
    assert set(r['libraries']) == {'baseline-cuda.so', 'libliftrs-cuda.so'}
    for name, item in r['libraries'].items():
        p = Path(item['path']); assert p.stat().st_size == item['bytes']
        with p.open('rb') as stream: assert hashlib.file_digest(stream, 'sha256').hexdigest() == item['sha256']
        assert item['source_revision'] == (r['baseline_revision'] if name=='baseline-cuda.so' else r['revision'])
    runpy.run_path(str(ROOT / 'experiments/streaming-client-cli/analyze.py'))['analyze'](HERE, 'paired-01', r['job_id'], study['CONFIG'])
