#!/usr/bin/env python3
"""Compare optional CPU carryless multiplication through the shared paired runner."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
OLD=runpy.run_path(str(ROOT/'experiments/streaming-arithmetic/run.py'))
BASE=OLD['BASE']
verify=OLD['verify']

def inventory(run,source,cache,out,record,defines):
    binary=cache/'inventory'
    run('inventory-build',['g++','-std=c++17','-O2','-I',str(source),*defines.split(),'experiments/streaming-product-tables/inventory.cpp','-o',binary],source,45)
    run('inventory',[binary],source,30)
    proof=cache/'clmul-proof'
    run('clmul-proof-build',['g++','-std=c++17','-O2','-I',str(source),*defines.split(),'experiments/streaming-field-clmul/check.cpp','-o',proof],source,30)
    run('clmul-proof',[proof],source,15)


def summarize(rows,labels=None):
    result=OLD['summarize'](rows)
    for row,a,b in zip(result,rows[:8],rows[8:]):
        row['baseline_owned_host_metadata_bytes']=a['owned_host_metadata_bytes']
        row['candidate_owned_host_metadata_bytes']=b['owned_host_metadata_bytes']
        row['extra_owned_host_metadata_bytes']=b['owned_host_metadata_bytes']-a['owned_host_metadata_bytes']
        assert row['extra_owned_host_metadata_bytes']>=0
    return result


paired=OLD['workload']
paired.__globals__.update(VARIANTS=(('baseline','-DLIFTRS_FIELD_SHORTCUTS=1 -DLIFTRS_PRODUCT_BITS=4 -DLIFTRS_FIELD_CLMUL=0'),('candidate','-DLIFTRS_FIELD_SHORTCUTS=1 -DLIFTRS_PRODUCT_BITS=4 -DLIFTRS_FIELD_CLMUL=1')),MODE_PREFLIGHT=inventory)
def workload(run,source,cache,out,record,env,go):
    paired(run,source,cache,out,record,env,go)
    record['scope']='Optional x86 CPU carryless base-field products plus binary-polynomial reduction,runtime feature dispatch with portable fallback;scalar shortcuts1/four-bit tables fixed. Immutable per-field reciprocal metadata;canonical polynomial/tower representation unchanged. Exhaustive small-field and sampled wide/Go/fallback proofs,metadata inventory,paired CPU/GPU five-FFT coefficient/setup/profile/I/O/device comparisons. No full-size or universal hardware/default claim.'

BASE['main'].__globals__['HERE']=HERE
if __name__=='__main__':
    OLD['COMMON']['CHECK'](OLD['OLD']['QUICK'],OLD['OLD']['ORDINARY'],OLD['NUMERICAL'])
    BASE['main'](workload)
