#!/usr/bin/env python3
"""Verify focused client codec integration with immutable source/payload seals."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
if __name__ == '__main__':
    suite = runpy.run_path(str(HERE / 'run.py'))
    shared = runpy.run_path(str(HERE.parents[1] / 'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    shared.__globals__.update(HERE=HERE, summarize=suite['summarize'])
    shared(limitations='Focused option/factory/source-binding/recovery and independent CPU/GPU output/wide private-I/O checks. Tiny API times are validation costs,not evidence of full-size codec benefit. Existing performance evidence96926 remains separate;Go defaults/forecast08 unchanged.')
