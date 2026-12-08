#!/usr/bin/env python3
"""Prepared s14 CPU streaming; new storage/deadline admission required."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
CPU=runpy.run_path(str(ROOT/'experiments/streaming-client-s13/run.py'))
CLI=CPU['CLI']
CONFIG=dict(CPU['CONFIG'],s=14,t=5,k=50976325,n=268435456,
 code_sha256='88d5ff39c5df8bdd4aa0f85fc19833ae673df95365b4fd862bb83936e5a0adf8',
 origin='parallel-s14/s14-m2-t5',code_name='online.bin',cache_prefix='',
 provenance='parallel-s14/cached/results.json',reference='historical-packed',
 oracle_name='word-packed.bin',oracle_sha256='f56ca77b8b50416105b711f5d0399bee9fcd2f4fbd975587478ed2f22e9ed08c',
 message_seed=71,fixture_test='TestStreamingSeededInputFixture',
 tile_bytes=64<<20,transpose_edge=4096,prefix_fuse_levels=11,fuse_levels=10,
 host_limit=512<<20,reference_seconds=120,cli_seconds=1200)
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE
CLI['BASE']['main'].__globals__['BUDGET']=dict(CLI['BASE']['main'].__globals__['BUDGET'],GPUs=0,cache_GiB=8,worker_seconds=1200,controller_seconds=1800,scheduler_seconds=2400)
if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])
