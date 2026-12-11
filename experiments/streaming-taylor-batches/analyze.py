#!/usr/bin/env python3
"""Verify paired numerical revisions and the identical injected benchmark."""
from pathlib import Path
import json
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

if __name__=='__main__':
    job=json.loads((HERE/'submission.json').read_text())['job_id']
    runpy.run_path(str(ROOT/'experiments/streaming-field-codec/analyze.py'))['analyze'](
        HERE,'batches-01',job,check='TestStreamingTaylorLargeBatch')
