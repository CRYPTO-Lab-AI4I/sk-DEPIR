#!/usr/bin/env python3
"""GPU streaming s13 reusing verified CPU input and resident-reference output."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
CPU=runpy.run_path(str(ROOT/'experiments/streaming-client-s13/run.py'))
CLI=CPU['CLI']
CONFIG=dict(CPU['CONFIG'],backends=['cuda'],
 reference_results='streaming-client-s13/runs/cpu-01/results.json',reference_job_id='94092',
 reference_results_sha256='a0b3efdb2922588bcc16647585faa06c19d370c34adb1d73c2f864e931929453',
 reference_profile_sha256='fe2b020eec07d98cfa1399395735d0f52080c0f6c696e8db0dd3d9d083d1924b')
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE
CLI['BASE']['main'].__globals__['BUDGET']=dict(CLI['BASE']['main'].__globals__['BUDGET'],GPUs=1)
if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])
