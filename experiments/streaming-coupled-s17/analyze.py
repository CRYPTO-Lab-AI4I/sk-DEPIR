#!/usr/bin/env python3
"""Verify direct field17 and repeated field18 evidence with shared seals."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
if __name__=='__main__':
    shared=runpy.run_path(str(HERE.parents[1]/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    suite=runpy.run_path(str(HERE/'run.py'))
    shared.__globals__.update(HERE=HERE,summarize=suite['summarize'])
    shared(limitations='Field17 coupled synthetic sparse-generator component;not canonical Lift-RS code/full encoding. Field18 forward/reverse two-sample range is not a statistical bound. Geometry/storage/generator extrapolation and consumer calibration remain explicit gaps.')
