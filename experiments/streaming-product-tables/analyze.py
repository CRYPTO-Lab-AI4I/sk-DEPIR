#!/usr/bin/env python3
"""Verify paired constant-table evidence with shared seals."""
from pathlib import Path
import runpy
import hashlib
import json
HERE=Path(__file__).resolve().parent
if __name__=='__main__':
    receipt=json.loads((HERE/'submission.json').read_text())
    out=HERE/'runs'/receipt['name']
    result=json.loads((out/'results.json').read_text())
    for mode in ('baseline','candidate'):
        v=result['versions'][mode]
        for path,sha in ((v['binary_path'],v['binary_sha256']),(v['library']['path'],v['library']['sha256'])):
            assert hashlib.sha256(Path(path).read_bytes()).hexdigest()==sha
        assert (out/mode/'cpu.pprof').stat().st_size>0

    shared=runpy.run_path(str(HERE.parents[1]/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    suite=runpy.run_path(str(HERE/'run.py'))
    shared.__globals__.update(HERE=HERE,summarize=suite['summarize'])
    shared(limitations='Fixed-order profiled paired four/eight-bit native table comparison,scalar shortcuts held fixed;both imported nibble and native table correctness checked. Setup/metadata are measured;no default or full-size RAM/speed claim.independent tiny Go proofs,large resident-matrix oracle shares native FFT arithmetic. Geometry/storage/generator extrapolation and consumer calibration remain unknown. No default,full-size speedup or constant-time claim.')
