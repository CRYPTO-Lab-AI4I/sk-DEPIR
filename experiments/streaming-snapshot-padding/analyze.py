#!/usr/bin/env python3
"""Independent source/plugin/payload/oracle checks with exact clear-mode labels."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    analyze=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    analyze.__globals__['HERE']=HERE
    analyze(labels=('full_clear','padding_only'),limitations='Fixed-order full versus padding-only initialization,profiled warm HPC NFS,one forward/inverse per CPU/hybrid shape. No full-size/statistical/consumer-hardware speedup or default promotion.')
