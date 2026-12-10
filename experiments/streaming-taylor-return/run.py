#!/usr/bin/env python3
"""Paired CUDA Taylor prefix download with separately compiled old/new plugins."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
PREVIOUS = runpy.run_path(str(ROOT / 'experiments/streaming-field-codec/run.py'))
BASE, workload = PREVIOUS['BASE'], PREVIOUS['workload']
VERIFY = PREVIOUS['VERIFY']
BASELINE = '5f9edf46040885915c51eaace53d6f314084e2c0'


def compare(versions):
    assert set(versions) == {'baseline', 'candidate'}
    old, new = (VERIFY(versions[k]) for k in ('baseline', 'candidate'))
    for a, b in zip(old, new):
        for k in ('label', 's', 'dimension', 'elements', 'width', 'stored_width', 'field_storage_bits', 'storage_host_payload_bytes', 'input_sha256', 'forward_sha256'):
            assert a[k] == b[k]
        for x, y in zip(a['samples'], b['samples']):
            for k in ('backend', 'inverse', 'output_sha256', 'owned_device_bytes', 'read_calls', 'write_calls', 'read_bytes', 'write_bytes', 'gpu_tile_calls', 'gpu_H2D_payload_bytes'):
                assert x[k] == y[k]
            for k in x['callbacks']:
                assert x['callbacks'][k]['calls'] == y['callbacks'][k]['calls']
                assert x['callbacks'][k]['words'] == y['callbacks'][k]['words']
            assert x.get('gpu_taylor_source_return_bytes_saved', 0) == 0
            if y['backend'] == 'cpu':
                assert y['gpu_D2H_payload_bytes'] == 0
            else:
                saved = y['gpu_taylor_source_return_bytes_saved']
                assert saved > 0 and x['gpu_D2H_payload_bytes']-y['gpu_D2H_payload_bytes'] == saved
    return versions


workload.__globals__.update(BASELINE=BASELINE, compare=compare, PER_VERSION_LIBRARY=True,
    SCOPE='Paired fixed-order profiled warm HPC NFS full-snapshot versus target-only CUDA Taylor download, with separate old/new plugins and source seals. Same CPU/hybrid subdomains, arithmetic, file I/O, upload/callback/device work; only Taylor D2H prefix differs. No full-size encoding, physical peak or statistical/laptop/SSD baseline.',
    CHECKS='^TestStreaming(TaylorTargetReturn|FieldWordsIO|FieldCodecFiveBytes|ByteFieldsView|ByteFieldsCapacity|CallbackProfile)$')
BASE['main'].__globals__['HERE'] = HERE

if __name__ == '__main__':
    BASE['main'](workload)
