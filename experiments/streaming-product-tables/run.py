#!/usr/bin/env python3
"""Compare wider native constant tables through the shared paired runner."""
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


def summarize(rows,labels=None):
    result=OLD['summarize'](rows)
    for row,a,b in zip(result,rows[:8],rows[8:]):
        row['baseline_owned_host_metadata_bytes']=a['owned_host_metadata_bytes']
        row['candidate_owned_host_metadata_bytes']=b['owned_host_metadata_bytes']
        row['extra_owned_host_metadata_bytes']=b['owned_host_metadata_bytes']-a['owned_host_metadata_bytes']
        assert row['extra_owned_host_metadata_bytes']>0
    return result


paired=OLD['workload']
paired.__globals__.update(VARIANTS=(('baseline','-DLIFTRS_FIELD_SHORTCUTS=1 -DLIFTRS_PRODUCT_BITS=4'),('candidate','-DLIFTRS_FIELD_SHORTCUTS=1 -DLIFTRS_PRODUCT_BITS=8')),MODE_PREFLIGHT=inventory)
def workload(run,source,cache,out,record,env,go):
    paired(run,source,cache,out,record,env,go)
    record['scope']='Four-bit versus eight-bit native constant-product lookup tables,scalar shortcuts1 held fixed. Imported Go nibble tables/ABI/field/storage preserved. Metadata-only full-geometry admission plus paired CPU/GPU five-FFT coefficient operators,independent arithmetic/Go/tiny proofs,setup/profiles/metadata/I/O/device costs. Explicit build option,not default/full-size validation.'

BASE['main'].__globals__['HERE']=HERE
if __name__=='__main__':
    OLD['COMMON']['CHECK'](OLD['OLD']['QUICK'],OLD['OLD']['ORDINARY'],OLD['NUMERICAL'])
    BASE['main'](workload)
