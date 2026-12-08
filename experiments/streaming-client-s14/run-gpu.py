#!/usr/bin/env python3
"""Prepared s14 GPU counterpart; run only after CPU review and resource agreement."""
from pathlib import Path
import runpy
m=runpy.run_path(str(Path(__file__).with_name('run.py')))
CLI=m['CLI']
CONFIG=dict(m['CONFIG'],backends=['cuda'])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['BUDGET']=dict(CLI['BASE']['main'].__globals__['BUDGET'],GPUs=1)
if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])
