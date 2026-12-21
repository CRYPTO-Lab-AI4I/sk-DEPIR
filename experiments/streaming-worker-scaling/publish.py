#!/usr/bin/env python3
"""Publish all verified phase responses; no complete-client ratios or new model."""
import hashlib
import json
from pathlib import Path
HERE = Path(__file__).resolve().parent


def publication(out):
    analysis = json.loads((out/'analysis.json').read_text())
    result = json.loads((out/'results.json').read_text())
    assert analysis['status'] == 'verified' and result['status'] == 'passed'
    assert analysis['job_id'] == result['job_id']
    assert analysis['revision'] == result['revision']
    rows = result['cases']
    vectors = result['vector_cases']
    assert vectors == json.loads((out/'vectors/cases.json').read_text())
    responses = []
    for s in (17,18):
        for backend in ('cpu','cuda'):
            def taylor(workers):
                values = [r['stats']['Taylor']/1e9 for r in rows
                          if (r['s'],r['backend'],r['workers']) == (s,backend,workers)]
                assert len(values) == 2
                return sum(values)
            def vector(workers,columns):
                samples = [v['seconds'] for r in vectors
                           if (r['s'],r['workers'],r['columns']) == (s,workers,columns)
                           for v in r['samples'] if v['backend'] == backend]
                assert len(samples) == 4
                return sum(samples)
            for workers in (4,8,16):
                responses.append(dict(s=s,backend=backend,workers=workers,
                    TaylorPhaseRatio=taylor(workers)/taylor(4),
                    RowsCallbackRatio=vector(workers,False)/vector(4,False),
                    ColumnsCallbackRatio=vector(workers,True)/vector(4,True)))
    return dict(job_id=result['job_id'],revision=result['revision'],responses=responses,
        source_sha256={name:hashlib.sha256((out/name).read_bytes()).hexdigest()
                       for name in ('results.json','analysis.json','vectors/cases.json')},
        scope='Taylor sums both zero/partial observations;true-width callbacks sum both directions/origins. Fixed16-core allocation/GOMAXPROCS4;ratios are not full-client speedups or hardware-independent calibration.')


if __name__ == '__main__':
    out = HERE/'runs/scaling-01'
    data = publication(out)
    (out/'worker-response.json').write_text(json.dumps(data,indent=2)+'\n')
    print(json.dumps(data,indent=2))
