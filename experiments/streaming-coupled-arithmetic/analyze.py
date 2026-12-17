#!/usr/bin/env python3
"""Check shared seals plus per-owner policy, dispatch and coupled phase results."""
from pathlib import Path
import hashlib
import json
import runpy

HERE = Path(__file__).resolve().parent
if __name__ == '__main__':
    receipt = json.loads((HERE / 'submission.json').read_text())
    out = HERE / 'runs' / receipt['name']
    result = json.loads((out / 'results.json').read_text())
    suite = runpy.run_path(str(HERE / 'run.py'))
    suite['verify'](result['cases'])
    for mode, requested in (('baseline', 0), ('candidate', 1)):
        version = result['versions'][mode]
        for path, digest in ((version['binary_path'], version['binary_sha256']),
                             (version['library']['path'], version['library']['sha256'])):
            assert hashlib.sha256(Path(path).read_bytes()).hexdigest() == digest
        assert (out / mode / 'cpu.pprof').stat().st_size > 0
        proof = json.loads((out / (mode + '-clmul-proof.log')).read_text())
        assert proof['requested'] == requested
        assert proof['active_fields'] == (7 if requested else 0)
        assert proof['exhaustive_cases'] == 87376 and proof['fallback_checks']
    shared = runpy.run_path(str(HERE.parents[1] / 'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    shared.__globals__.update(HERE=HERE, summarize=suite['summarize'])
    shared(limitations='Matched runtime arithmetic/cache coupled synthetic coefficient component. Small geometry/sparse generator/warm storage;not full encoding,actual full-domain vector lengths,statistical bound or consumer measurement.')
