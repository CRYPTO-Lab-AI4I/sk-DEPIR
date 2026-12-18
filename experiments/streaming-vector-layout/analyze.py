#!/usr/bin/env python3
"""Verify native-layout actual geometry, source, payloads and profiles."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
if __name__ == '__main__':
    suite = runpy.run_path(str(HERE / 'run.py'))
    shared = runpy.run_path(str(ROOT / 'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    shared.__globals__.update(HERE=HERE, summarize=suite['summarize'])
    shared(limitations='Matched actual-width private-file/vector phases,selected clmul/native codec held fixed. Warm HPC storage,fixed order,profiled;callback includes transfers/validation,flush separate. Not full encoding,consumer hardware,cache interaction or a confidence bound. Scalar default retained pending measured complete-phase evidence.')
