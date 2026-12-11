#!/usr/bin/env python3
"""Matched CPU/CUDA transforms before/after bulk native file serialization."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
PREVIOUS = runpy.run_path(str(ROOT / 'experiments/streaming-field-codec/run.py'))
BASE, compare, workload = PREVIOUS['BASE'], PREVIOUS['compare'], PREVIOUS['workload']
BASELINE = 'd09f3734fb2998d1a4c45de8551587b6238cb5a2'
EXPECTED = (('s16-native', 16, 8, 0), ('s18-native', 18, 5, 0), ('s18-byte', 18, 5, 36))
VERIFY = runpy.run_path(str(ROOT / 'experiments/streaming-coefficient-profile/run.py'))['verify']


def verify(rows):
    checked = VERIFY(rows, expected=EXPECTED)
    for key in ('input_sha256', 'forward_sha256'):
        assert checked[1][key] == checked[2][key], 'native/compact control differs'
    return checked


compare.__globals__['VERIFY'] = verify
workload.__globals__.update(BASELINE=BASELINE, VERIFY=verify,
    PROFILE_TEST='TestStreamingNativeIOProfile',
    SHARED_FIXTURE='encoding/liftrs-shared/streaming_native_io_profile_test.go',
    CHECKS='^TestStreaming(NativeIO(Errors)?|FieldWordsIO|FieldCodecFiveBytes|ByteFieldsView|ByteFieldsCapacity|CallbackProfile)$',
    ORDINARY_CHECKS='^TestStreaming(NativeIO(Errors)?|FieldWordsIO|FieldCodecFiveBytes|ByteFieldsView|ByteFieldsCapacity)$',
    SCOPE='Matched fixed-order baseline/candidate profiled warm HPC NFS full bounded forward/inverse CPU/hybrid transforms: s16/native and s18/native-or-five-byte, dimension22. Shared injected fixture and sealed CUDA plugin. Identical numerical work, source/oracle/hashes/file calls/bytes/GPU transfers/owned buffers. Candidate removes scalar native serialization on little-endian hosts; read staging and failure semantics retained. No full-size, statistical, laptop/SSD or physical-memory-minimum claim.')
BASE['main'].__globals__['HERE'] = HERE

if __name__ == '__main__':
    BASE['main'](workload)
