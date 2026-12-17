#!/usr/bin/env python3
"""Verify coupled field-width/profile evidence using shared source/payload checks."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
if __name__=='__main__':
    shared=runpy.run_path(str(HERE.parents[1]/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    suite=runpy.run_path(str(HERE/'run.py'))
    shared.__globals__.update(HERE=HERE,summarize=suite['summarize'])
    shared(limitations='Synthetic sparse-generator coefficient component,real s16/s18 arithmetic,CPU/GPU,profiled warm HPC NFS. Complete sample includes final flush/fsync;setup/oracle outside. Not genuine Lift-RS preprocessing,full encoding,global32/36 geometry or consumer performance;cache fractions transfer across size only as an explicit projection.')
