#!/usr/bin/env python3
"""Verify exact control substitution and shared numerical/source evidence."""
import hashlib
import json
from pathlib import Path
import runpy
import subprocess

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


def main():
    receipt=json.loads((HERE/'submission.json').read_text())
    out=ROOT/receipt['results']
    result=json.loads((out/'results.json').read_text())
    suite=runpy.run_path(str(HERE/'run.py'))
    original=subprocess.check_output(['git','show',result['revision']+':'+suite['SOURCE_FILE']],cwd=ROOT).decode()
    for mode in ('baseline','candidate'):
        v=result['versions'][mode]
        expected=suite['patched'](original,mode).encode()
        assert (out/mode/'transpose-build.go.txt').read_bytes()==expected
        assert v['transpose_source']['built_sha256']==hashlib.sha256(expected).hexdigest()
        assert v['transpose_source']['original_sha256']==result['source_sha256'][suite['SOURCE_FILE']]
        for path,digest in ((v['binary_path'],v['binary_sha256']),
                            (v['library']['path'],v['library']['sha256'])):
            assert hashlib.sha256(Path(path).read_bytes()).hexdigest()==digest
        assert (out/mode/'cpu.pprof').stat().st_size>0
    assert '0 allocs/op' in (out/'local-kernel.log').read_text()
    shared=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    shared.__globals__.update(HERE=HERE,summarize=suite['summarize'])
    shared(limitations='Matched bounded five-FFT CPU/GPU coefficients and local kernel;warm HPC storage,fixed control order,not measured full encoding/consumer gains. Same memory/I/O/device/cache payload,reference source call substitution explicitly sealed.')


if __name__=='__main__':main()
