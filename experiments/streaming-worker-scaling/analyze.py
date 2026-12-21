#!/usr/bin/env python3
"""Verify extra callback evidence before shared source/library/payload proofs."""
import json
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def analyze():
    suite=runpy.run_path(str(HERE/'run.py'))
    receipt=json.loads((HERE/'submission.json').read_text())
    out=HERE/'runs'/receipt['name']
    record=json.loads((out/'results.json').read_text())
    vectors=suite['verify_vectors'](record['vector_cases'])
    assert vectors==json.loads((out/'vectors/cases.json').read_text())
    shared=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    shared.__globals__.update(HERE=HERE,summarize=suite['summarize'])
    return shared(limitations='Fixed16-core allocation/GOMAXPROCS4,4/8/16 native workers,CPU/GPU. Synthetic coefficient phases include flush/fsync;actual s17/s18 vector callbacks are separate,no private I/O. Not full encoding,arbitrary hardware,local-storage cache curve or automatic worker pricing.')


if __name__=='__main__':analyze()
