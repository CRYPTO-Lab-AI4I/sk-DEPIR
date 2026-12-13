#!/usr/bin/env python3
"""Reuse source/payload/oracle checks with truthful scalar/native layout labels."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    analyze=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    analyze.__globals__['HERE']=HERE
    analyze(labels=('scalar_layout','native_layout'),limitations='Fixed-order scalar then native rearrangement;profiled warm HPC NFS,one forward/inverse per CPU/hybrid shape. No full-size/statistical/consumer GPU/SSD/network ETA or production default promotion.')
