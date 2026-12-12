#!/usr/bin/env python3
"""Prepared s17 GPU streaming; expanded resources require admission."""
import copy
from pathlib import Path
import runpy
import shutil

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-s16-gpu/run.py'))
CLI=PREVIOUS['CLI']
TEMPLATE=dict(PREVIOUS['CONFIG'],s=17,k=3876566203,n=17179869184,
    code_sha256='bf61a05605bb446f633411151ef6da11a736b7d5065a777fde615aa9acc71076',
    origin='gpu-s17-full-preprocessing/s17-m2-t5/code',
    provenance='gpu-s17-full-preprocessing/runs/resume-02/results.json',provenance_sha256='03b6f03df85a9c8d7ee3d5649de13e320d8ef22b08dd799cfb105020e1a0a9a0',
    code_sha_path=['stage_manifests','code','files','online.bin','sha256'],
    oracle_name=None,oracle_sha256='90bbdca5a34ca09b13bf44d274e7a9ec93b859d94b6778061ce62c2ebadb42f1',
    oracle_source=dict(results='s17-full-encoding/runs/gpu-retry-02/gpu/results.json',results_sha256='aeeebaddcb9b2afed6dc94c49a11c5a32d18954950d59c13cd441552a35948d7',
        path='s17-full-encoding/gpu-retry-02/gpu/word-packed.bin',
        sha_path=['phases','phases','pack-output','sha256']),
    fixture_checks='^TestStreaming(SeededPacking.*|SeededWideCodeLimit|HistoricalPackedFixture|BorrowedPackedFixture)$',
    backend_host_reserve=32<<20,reference_seconds=1800,cli_seconds=36*3600,
    prefix_fuse_levels=7,transpose_edge=2048)
CONFIG={}

def configure(packed=False,gpu_blocks=False):
    """Only explicit packed preset changes temporary storage; native is default."""
    CONFIG.clear();CONFIG.update(copy.deepcopy(TEMPLATE))
    CONFIG['schedules']=[dict(prefix='byte-' if packed else 'native-',disk_mode='reuse',
        record_packing='byte',field_packing='byte' if packed else 'native',bucket_bits=12,
        bucket_bytes=256<<10,tag_bytes=4<<20,fuse_levels=6,cuda_library='libliftrs-cuda.so')]
    if gpu_blocks:
        CONFIG['schedules'][0].update(prefix=('byte' if packed else 'native')+'-gpu-blocks-',gpu_blocks=True)
    CLI['workload'].__globals__['CONFIG']=CONFIG
    CLI['BASE']['main'].__globals__['HERE']=HERE
    CLI['BASE']['main'].__globals__['BUDGET']=dict(
        CLI['BASE']['main'].__globals__['BUDGET'],cache_GiB=192 if packed else 256,
        worker_seconds=36*3600,controller_seconds=40*3600,scheduler_seconds=48*3600)

configure()

def workload(run,source,cache,out,record,env,go):
    budget=CLI['BASE']['main'].__globals__['BUDGET']
    assert shutil.disk_usage(cache).free>=budget['cache_GiB']<<30,'free cache space below proposed cap'
    CLI['workload'](run,source,cache,out,record,env,go)
    record['scope']='Complete profiled s17 GPU streaming encoding and ordinary-build recovery, existing HPC code borrowed from75832 and separate sealed packed oracle from76706. Seed71 input generated in bounded buffers; no preprocessing or reference encoding. Small default Taylor windows, explicit native/optional byte temporary fields. Warm HPC NFS, native shared arithmetic oracle, no laptop/SSD/physical-memory minimum/full s18 result.'

if __name__=='__main__':CLI['BASE']['main'](workload)
