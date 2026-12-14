#!/usr/bin/env python3
"""Verify source/plugin/cache and complete CPU/GPU vector-limit comparison."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    analyze=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    analyze.__globals__['HERE']=HERE
    analyze(labels=('baseline','large','limited'),limitations='Fixed-order profiled warm HPC NFS dimension25/s18 CPU/GPU forward/inverse comparison. Final pair has same storage/fusion/I/O/words/transfers/owned device but separate vector compute batching. Not full database/global36/statistical/consumer performance or default promotion.')
