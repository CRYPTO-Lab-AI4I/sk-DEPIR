#!/usr/bin/env python3
"""Prepared full s16 memory comparison; expanded storage/time admission required."""
import argparse
import copy
from pathlib import Path
import runpy
import shutil
import sys

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-s16-batches/run.py'))
CLI=PREVIOUS['CLI']
CONFIG={}


def configure(backend):
    assert backend in ('cpu','cuda')
    CONFIG.clear();CONFIG.update(copy.deepcopy(PREVIOUS['CONFIG']))
    CONFIG.update(backends=[backend],cli_seconds=(12 if backend=='cpu' else 6)*3600,
        host_limit=2<<30,backend_host_reserve=32<<20,transpose_edge=2048)
    CONFIG['schedules']=[dict(PREVIOUS['CONFIG']['schedules'][0],prefix=label+'-',
        tile_bytes=tile,prefix_tile_bytes=64<<20,prefix_fuse_levels=9,fuse_levels=fused,
        vector_words=16<<20,taylor_words=1<<20,taylor_reads='coalesced',field_packing='byte',
        gpu_blocks=backend=='cuda')
        for label,tile,fused in [('baseline',64<<20,8),('full-tile',128<<20,9)]]
    CLI['workload'].__globals__['CONFIG']=CONFIG
    CLI['BASE']['main'].__globals__['HERE']=HERE
    CLI['BASE']['main'].__globals__['BUDGET'].update(cpus=4,GPUs=int(backend=='cuda'),
        cache_GiB=48,worker_seconds=CONFIG['cli_seconds'],
        controller_seconds=(30 if backend=='cpu' else 16)*3600,
        scheduler_seconds=(36 if backend=='cpu' else 20)*3600)


def workload(run,source,cache,out,record,env,go):
    assert shutil.disk_usage(cache).free>=48<<30
    CLI['workload'](run,source,cache,out,record,env,go)
    record['scope']='Full s16 paired memory comparison on one explicit backend:64/64MiB prefix/full tiles versus64/128MiB,full fusion8->9,fixed64MiB vector batches,4 workers,byte fields/records,reuse/coalesced. Verified94747 input/oracle/profile and original code reused. Complete canonical output/source/ordinary recovery/profiles/guards,not a consumer-hardware or full wide s17/18 result.'


if __name__=='__main__':
    parser=argparse.ArgumentParser(add_help=False);parser.add_argument('--backend',required=True,choices=['cpu','cuda'])
    args,remaining=parser.parse_known_args();configure(args.backend);sys.argv=[sys.argv[0]]+remaining
    CLI['BASE']['main'](workload)
