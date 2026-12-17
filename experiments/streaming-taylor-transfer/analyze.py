#!/usr/bin/env python3
"""Verify source/plugin evidence and the exact metadata-only traffic audit."""
import hashlib
import json
from pathlib import Path
import runpy
import subprocess

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
if __name__ == '__main__':
    receipt = json.loads((HERE / 'submission.json').read_text())
    out = HERE / 'runs' / receipt['name']
    record = json.loads((out / 'results.json').read_text())
    plans = record['input_plans']
    raw = subprocess.check_output(['git', 'show', plans['source_revision'] + ':' + plans['source']], cwd=ROOT)
    assert hashlib.sha256(raw).hexdigest() == plans['source_sha256']
    assert hashlib.sha256(Path(plans['path']).read_bytes()).hexdigest() == plans['sha256']
    suite = runpy.run_path(str(HERE / 'run.py'))
    assert json.loads(Path(plans['path']).read_text()) == suite['select_plans'](json.loads(raw))
    shared = runpy.run_path(str(ROOT / 'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    shared.__globals__.update(HERE=HERE, summarize=suite['summarize'])
    shared(limitations='Exact current scheduling payload counts for an unimplemented indexed-source interface. No throughput/latency claim, future map/copy/kernel costs unknown; CPU has no H2D. Quick CPU/GPU numerical correctness independent of metadata timing.')
