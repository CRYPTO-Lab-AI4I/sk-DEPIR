#!/usr/bin/env python3
"""Verify full-geometry vectors evidence with shared seals."""
from pathlib import Path
import runpy
import hashlib
import json
HERE=Path(__file__).resolve().parent
if __name__=='__main__':
    receipt=json.loads((HERE/'submission.json').read_text())
    out=HERE/'runs'/receipt['name']
    result=json.loads((out/'results.json').read_text())
    for mode in ('baseline','candidate'):
        v=result['versions'][mode]
        for path,sha in ((v['binary_path'],v['binary_sha256']),(v['library']['path'],v['library']['sha256'])):
            assert hashlib.sha256(Path(path).read_bytes()).hexdigest()==sha
        assert (out/mode/'cpu.pprof').stat().st_size>0

    shared=runpy.run_path(str(HERE.parents[1]/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    suite=runpy.run_path(str(HERE/'run.py'))
    shared.__globals__.update(HERE=HERE,summarize=suite['summarize'])
    verified=shared(limitations='Per-client runtime portable/clmul,all build prototypes0/four-bit tables. Actuals17/s18 vector geometry,8/64MiB batches,Go Horner/inverse/CPU/GPU/paired hashes,mixed-owner/tiny output proofs and dispatch. Setup/resources measured,no full FFT/database/I/O benchmark.')

    dispatch={}
    for mode,requested in (('baseline',0),('candidate',1)):
        proof=json.loads((out/(mode+'-clmul-proof.log')).read_text())
        assert proof['requested']==requested and proof['exhaustive_cases']==87376 and proof['fallback_checks']
        assert proof['active_fields']in(0,7)
        inventory=[json.loads(line)for line in(out/(mode+'-inventory.log')).read_text().splitlines()]
        assert len(inventory)==8
        assert all(r['clmul_requested']==requested and r['clmul_active']==int(proof['active_fields']==7)for r in inventory)
        dispatch[mode]=proof
    verified['hardware_dispatch']=dispatch
    verified['candidate_acceleration_active']=dispatch['candidate']['active_fields']==7
    (out/'analysis.json').write_text(json.dumps(verified,indent=2)+'\n')
    print(json.dumps(dict(hardware_dispatch=dispatch)))
