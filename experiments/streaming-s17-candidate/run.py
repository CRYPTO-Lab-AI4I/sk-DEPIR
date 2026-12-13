#!/usr/bin/env python3
"""Full s17 candidate preset, sharing one encoder and immutable reference."""
import argparse
from pathlib import Path
import runpy
import sys

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-s17-gpu/run.py'))
CLI,CONFIG=PREVIOUS['CLI'],PREVIOUS['CONFIG']
BASE=CLI['BASE']


def configure(backend):
    """Only backend and generous CPU deadline differ; layout stays matched."""
    assert backend in ('cpu','cuda')
    PREVIOUS['configure'](packed=True,gpu_blocks=backend=='cuda')
    CONFIG.update(backends=[backend],cli_seconds=(84 if backend=='cpu' else 36)*3600)
    CONFIG['schedules'][0].update(prefix='candidate-',taylor_reads='coalesced')
    BASE['main'].__globals__['HERE']=HERE
    BASE['main'].__globals__['BUDGET'].update(GPUs=int(backend=='cuda'),cache_GiB=192,
        worker_seconds=CONFIG['cli_seconds'],controller_seconds=(88 if backend=='cpu' else 40)*3600,
        scheduler_seconds=(96 if backend=='cpu' else 48)*3600)


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['scope']='Full s17 candidate: shared compact/reuse/byte-record/coalesced/small-batch schedule, explicit CPU-only or GPU-block CUDA backend. Sealed75832 code/76706 seed71 oracle; no preprocessing or reference encoding. Complete output/commit/ordinary recovery,profiles and guards; warm HPC NFS,not consumer-hardware or full s18 validation.'


if __name__=='__main__':
    parser=argparse.ArgumentParser(add_help=False)
    parser.add_argument('--backend',required=True,choices=['cpu','cuda'])
    args,remaining=parser.parse_known_args()
    configure(args.backend)
    sys.argv=[sys.argv[0]]+remaining
    BASE['main'](workload)
