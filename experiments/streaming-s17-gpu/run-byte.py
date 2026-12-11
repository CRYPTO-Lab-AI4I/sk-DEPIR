#!/usr/bin/env python3
"""Explicit optional five-byte temporary-field preset; own budget needs approval."""
from pathlib import Path
import runpy

if __name__=='__main__':
    study=runpy.run_path(str(Path(__file__).with_name('run.py')))
    study['configure'](packed=True)
    study['CLI']['BASE']['main'](study['workload'])
