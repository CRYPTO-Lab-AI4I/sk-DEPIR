#!/usr/bin/env python3
"""Verify source/payload/output/recovery and public memory-plan equality."""
import hashlib
import json
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
if __name__ == '__main__':
    receipt = json.loads((HERE / 'submission.json').read_text())
    study = runpy.run_path(str(HERE / 'run.py'))
    out = HERE / 'runs' / receipt['name']
    record = json.loads((out / 'results.json').read_text())
    for item in record['libraries'].values():
        path = Path(item['path'])
        assert path.stat().st_size == item['bytes'] and item['source_revision'] == record['revision']
        assert hashlib.sha256(path.read_bytes()).hexdigest() == item['sha256']
    assert study['verify_plans'](record, out) == record['memory_plans_verified']
    runpy.run_path(str(ROOT / 'experiments/streaming-client-cli/analyze.py'))['analyze'](HERE, receipt['name'], receipt['job_id'], study['CONFIG'])
