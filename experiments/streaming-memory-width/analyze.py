#!/usr/bin/env python3
"""Independent source/plugin/final-cache plus all complete-transform checks."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    analyze=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    analyze.__globals__['HERE']=HERE
    analyze(labels=('baseline','tile','fused'),limitations='Fixed-order64MiB/f5,128MiB/f5,128MiB/f6,one forward/inverse per CPU/GPU case,profiled warm HPC NFS dimension25/s18 fields. Same deterministic final cache reused;all per-case hashes/checks saved. Not full s18/global36/consumer timing or default promotion.')
