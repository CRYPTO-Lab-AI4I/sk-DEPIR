#!/usr/bin/env python3
"""Verify true-width phase source/plugin/payload/profile and paired references."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
if __name__ == '__main__':
    suite = runpy.run_path(str(HERE / 'run.py'))
    shared = runpy.run_path(str(ROOT / 'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    shared.__globals__.update(HERE=HERE, summarize=suite['summarize'])
    shared(limitations='True vector lengths with bounded uncached-code-path warm HPC private-file batches. CPU callback includes native validation/cgo;GPU callback includes transfers/device waits. Fixture creation,oracle/hash/readback outside phase;flush separate. Not full encoding,cold/commodity storage,cache interaction,consumer speedup or a confidence bound.')
