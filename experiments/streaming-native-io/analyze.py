#!/usr/bin/env python3
"""Check both source revisions, numerical work, retained files and profiles."""
import json
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]

if __name__ == '__main__':
    receipt = json.loads((HERE / 'submission.json').read_text())
    runpy.run_path(str(ROOT / 'experiments/streaming-field-codec/analyze.py'))['analyze'](
        HERE, receipt['name'], receipt['job_id'], check='TestStreamingNativeIOErrors')
