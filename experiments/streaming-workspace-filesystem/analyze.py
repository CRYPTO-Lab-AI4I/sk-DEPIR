#!/usr/bin/env python3
"""Verify same-code filesystem comparison and node-local persistence evidence."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def main():
    receipt=json.loads((HERE/'submission.json').read_text())
    out=ROOT/receipt['results'];r=json.loads((out/'results.json').read_text())
    assert r['status']=='passed' and r['job_id']==receipt['job_id'] and r['revision']==receipt['revision']
    assert all(c['exit_code']==0 and c['guard'] is None for c in r['commands'])
    if r.get('skipped'):
        assert not r['cases']
        result=dict(status='skipped',reason=r['skipped'],filesystems=r['filesystems'])
        (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
        print(json.dumps(result,indent=2))
        return
    suite=runpy.run_path(str(HERE/'run.py'))
    for name in ('baseline','candidate'):
        v=r['versions'][name]
        for path,digest in ((v['binary_path'],v['binary_sha256']),
                            (v['library']['path'],v['library']['sha256'])):
            assert hashlib.sha256(Path(path).read_bytes()).hexdigest()==digest
        assert (out/name/'cpu.pprof').stat().st_size>0
    saved=json.loads((out/'candidate/persistence.json').read_text())
    assert saved['durable_payloads']==r['versions']['candidate']['payloads']
    assert sum(p['bytes']for p in saved['durable_payloads'].values())==sum(p['bytes']for p in r['versions']['candidate']['measured_payloads'].values())
    shared=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    shared.__globals__.update(HERE=HERE,summarize=suite['summarize'])
    shared(limitations='Same code/options,shared/local warm private files,fixed order. Local mount type does not establish consumer SSD/cold-I/O or full encoding latency. Node-local files independently copied/hashed to durable shared storage after timing.')


if __name__=='__main__':main()
