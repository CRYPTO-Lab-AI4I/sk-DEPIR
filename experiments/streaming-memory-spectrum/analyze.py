#!/usr/bin/env python3
"""Verify larger odd-width RAM curve and compare CPU/GPU endpoints."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
if __name__=='__main__':
    analyze=runpy.run_path(str(HERE.parents[1]/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    analyze.__globals__['HERE']=HERE
    analyze(labels=('file','quarter','half','all'),limitations='Profiled fixed-order warm HPC NFS s18-field dimension25 CPU/GPU transform curve. Includes preload,dirty flush and fsync;not full encoding,consumer storage,statistical bound or measured full-size runtime.')
