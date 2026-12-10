#!/usr/bin/env python3
"""Paired typed-field I/O comparison using the existing conversion experiment."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
PREVIOUS = runpy.run_path(str(ROOT / 'experiments/streaming-field-codec/run.py'))
BASE, compare, workload = PREVIOUS['BASE'], PREVIOUS['compare'], PREVIOUS['workload']
BASELINE = '549e57272cee2025af5a199a89e90df0e867208e'
workload.__globals__.update(BASELINE=BASELINE,
    SCOPE='Paired fixed-order profiled warm HPC NFS typed five-byte field-word transfers versus verified codec. Same CPU/hybrid subdomains, source/oracle/output/I/O/callback/transfer checks and profiles; ordinary CPU build. No new layout/default/ABI, full-size or physical-peak claim.',
    CHECKS='^TestStreaming(FieldWordsIO|FieldCodecFiveBytes|ByteFieldsView|ByteFieldsCapacity|CallbackProfile)$',
    ORDINARY_CHECKS='^TestStreaming(FieldWordsIO|FieldCodecFiveBytes|ByteFieldsView|ByteFieldsCapacity)$')
BASE['main'].__globals__['HERE'] = HERE

if __name__ == '__main__':
    BASE['main'](workload)
