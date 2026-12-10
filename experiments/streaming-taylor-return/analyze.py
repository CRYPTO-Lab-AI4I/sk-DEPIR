#!/usr/bin/env python3
"""Check both plugin seals and target/suffix regression before paired review."""
from pathlib import Path
import hashlib
import json
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]

if __name__ == '__main__':
    r = json.loads((HERE / 'runs/return-01/results.json').read_text())
    assert 'PASS: TestStreamingTaylorTargetReturn' in (HERE / 'runs/return-01/codec-checks.log').read_text()
    assert set(r['libraries']) == {'baseline', 'candidate'}
    for name, item in r['libraries'].items():
        p = Path(item['path'])
        assert p.stat().st_size == item['bytes']
        with p.open('rb') as stream: assert hashlib.file_digest(stream, 'sha256').hexdigest() == item['sha256']
        assert item['source_revision'] == (r['baseline_revision'] if name=='baseline' else r['revision'])
    runpy.run_path(str(ROOT / 'experiments/streaming-field-codec/analyze.py'))['analyze'](HERE, 'return-01', r['job_id'])
