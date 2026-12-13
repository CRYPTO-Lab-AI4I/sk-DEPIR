#!/usr/bin/env python3
"""Reuse full source, plugin, payload and transform audit for four combinations."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    analyzer=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    analyzer.__globals__['HERE']=HERE
    analyzer()
