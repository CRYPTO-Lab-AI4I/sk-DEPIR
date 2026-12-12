#!/usr/bin/env python3
"""Explicit native-field GPU-block preset; expanded budget requires approval."""
from pathlib import Path
import runpy

if __name__=='__main__':
 study=runpy.run_path(str(Path(__file__).with_name('run.py')))
 study['configure'](packed=False,gpu_blocks=True)
 study['CLI']['BASE']['main'](study['workload'])
