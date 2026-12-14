#!/usr/bin/env python3
"""Verify RAM retention curve including flush and backing-file byte accounting."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    analyze=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    analyze.__globals__['HERE']=HERE
    analyze(labels=('file','quarter','half','all'),limitations='Fixed-order profiled warm HPC NFS s18-field dimension22 CPU/GPU microbenchmarks,one forward/inverse per RAM point. Fixed geometry/arithmetic;extra5/10/20MiB retains serialized state across FFT stages with preload/final flush. Not full encoding/global36,consumer storage,RSS hard cap or automatic fastest selection.')
