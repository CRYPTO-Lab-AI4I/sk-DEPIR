#!/usr/bin/env python3
"""Complete non-byte-aligned s10 CLI run using the shared retained-data runner."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
CLI=runpy.run_path(str(ROOT/'experiments/streaming-client-cli/run.py'))
CONFIG=dict(CLI['CONFIG'],s=10,t=5,k=146641,n=1048576,support_width=8,
 code_sha256='3ab552f2ea40fe7b8ee39e2aabde2852f8fc536e9945fb7237fee188f357877e',
 support_sha256='21571d985385cf06cab68d9089c74879048b3f9a00592a5880798a5899cd4693',
 origin='distributed-discovery-restart/recovery-01/cold',
 provenance='distributed-discovery-restart/runs/recovery-01/results.json',
 tile_bytes=1<<20,transpose_edge=512,fuse_levels=8)
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE
if __name__=='__main__':CLI['BASE']['main'](CLI['workload'])
