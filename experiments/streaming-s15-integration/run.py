#!/usr/bin/env python3
"""Full s15 old/new GPU-plugin integration using sealed existing inputs."""
from pathlib import Path
import runpy
import shutil

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
PREVIOUS = runpy.run_path(str(ROOT / 'experiments/streaming-disk-s15-gpu/run.py'))
CLI = PREVIOUS['CLI']
BASELINE = '5f9edf46040885915c51eaace53d6f314084e2c0'
CONFIG = dict(PREVIOUS['CONFIG'], fixture_checks=None, oracle_name=None,
    reference_results='streaming-disk-s15-gpu/runs/disk-01/results.json',
    reference_results_sha256='ea7198b948e6f5506a3fc499e46163f1f067e6e5bd4e9b3eed3296528578e142', reference_job_id='94536',
    reference_profile_sha256='a750806ae9c01f4c55173813fdef79747b98458f89fc196c7d72a8e6e3961d6a',
    reference_profile_kind='Historical seed71 input preparation and retained-source checks from 94536; no reference encoding or current-job allocation',
    schedules=[dict(prefix=label+'-', cuda_library=library, disk_mode='reuse',
        record_packing='byte', field_packing='native', bucket_bits=12,
        bucket_bytes=256<<10, tag_bytes=4<<20, fuse_levels=9)
        for label, library in [('old', 'baseline-cuda.so'), ('target', 'libliftrs-cuda.so')]])
CLI['workload'].__globals__['CONFIG'] = CONFIG
CLI['BASE']['main'].__globals__['HERE'] = HERE


def workload(run, source, cache, out, record, env, go):
    assert shutil.disk_usage(cache).free >= 12<<30, 'free cache space below admitted cap'
    old = source.parent / 'baseline-source'; old.mkdir()
    snapshot = runpy.run_path(str(ROOT / 'experiments/gpu-staged-transport/run.py'))['snapshot']
    record['baseline_revision'] = BASELINE
    record['baseline_source_sha256'] = snapshot(BASELINE, old)
    library = cache / 'baseline-cuda.so'
    run('baseline-cuda-build', ['nvcc', '-std=c++17', '-O3', '-lineinfo', '-arch=sm_90', '-shared', '-Xcompiler=-fPIC,-pthread', 'encoding/liftrs-cuda/matrix.cu', 'encoding/liftrs-cuda/preparation.cu', '-o', library], old, 180)
    record['library_source_revisions'] = {'baseline-cuda.so': BASELINE, 'libliftrs-cuda.so': record['revision']}
    CLI['workload'](run, source, cache, out, record, env, go)
    record['environment'] = {key:env.get(key) for key in ('SLURM_JOB_NODELIST', 'SLURM_CPUS_PER_TASK', 'CUDA_VISIBLE_DEVICES')}
    record['scope'] = 'Two complete profiled s15 GPU streaming encodings, same current Go/C++ CLI and parameters with separately source-built old/full-return and target-only-return CUDA plugins. Sealed 94536 input/oracle/profile reused, original code borrowed, ordinary recovery for each. Fixed order warm HPC NFS, shared native historical oracle; no CPU/full s16-18/laptop/SSD/statistical/physical-peak result.'


if __name__ == '__main__':
    CLI['BASE']['main'](workload)
