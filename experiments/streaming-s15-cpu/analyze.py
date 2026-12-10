#!/usr/bin/env python3
"""Verify complete saved CPU CLI/source/output/recovery evidence offline."""
from pathlib import Path
import json
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]

if __name__ == '__main__':
    receipt = json.loads((HERE / 'submission.json').read_text())
    config = runpy.run_path(str(HERE / 'run.py'))['CONFIG']
    runpy.run_path(str(ROOT / 'experiments/streaming-client-cli/analyze.py'))['analyze'](
        HERE, receipt['name'], receipt['job_id'], config)
