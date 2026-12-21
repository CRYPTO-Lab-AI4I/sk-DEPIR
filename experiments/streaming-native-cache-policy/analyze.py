#!/usr/bin/env python3
"""Verify coupled field-width/profile evidence using shared source/payload checks."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
if __name__=='__main__':
    shared=runpy.run_path(str(HERE.parents[1]/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    suite=runpy.run_path(str(HERE/'run.py'))
    shared.__globals__.update(HERE=HERE,summarize=suite['summarize'])
    shared(limitations='Modern native versus serialized RAM at equal budget/coverage and full endpoints,s17/s18,CPU/GPU. Synthetic2^22 coefficient domains,warm HPC NFS,flush/fsync included,setup/oracle outside. Not full encoding,actual global vector geometry,consumer/local-storage cache calibration or automatic native default.')
