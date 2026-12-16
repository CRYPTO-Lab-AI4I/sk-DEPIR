#!/usr/bin/env python3
"""Validate shared packing-scratch reuse with existing coefficient references."""
import hashlib
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-borrowed-tiles/run.py'))
BASE=PREVIOUS['BASE']
verify=PREVIOUS['verify']
OLD=ROOT/'experiments/streaming-borrowed-tiles/runs/borrow-01/results.json'
PREVIOUS['PREVIOUS']['workload'].__globals__.update(QUICK='^TestStreaming(VectorScratch|VectorReadAhead(|Errors|Plan)|NativeBorrow(|Admission)|NativeWorkspace(|Admission|Race|FlushFailure)|WorkspacePrefixReference|PublicRecovery)$',RACE='^TestStreaming(VectorReadAhead(|Errors)|NativeWorkspaceRace)$')
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['prior_comparison']=dict(path=str(OLD),sha256=hashlib.sha256(OLD.read_bytes()).hexdigest())
    record['scope']='Shared vector packing scratch reuse. Ordinary32/64-bit allocation/layout/tail/error tests and joined read-ahead races;8 CPU/GPU coefficient samples with genuine retained s10 independent oracle and s4/s18 prefix arithmetic. Existing partial/full native copy/borrow choices unchanged. Same callback geometry,peak admitted RAM,device/file capacities and I/O. Timers include coefficients/final flush/fsync;setup/oracle output outside. Prior95611 timings are cross-job screening,not isolated speedup or a full-size curve.'


if __name__=='__main__':BASE['main'](workload)
