#!/usr/bin/env python3
"""Verify loopback HTTP integration, immutable evidence and transport costs."""
import argparse
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--receipt',default='submission.json');args=p.parse_args()
    helper=runpy.run_path(str(ROOT/'experiments/streaming-range-client/analyze.py'))
    r,local,ranges,out,seals,status=helper['verify_evidence'](HERE,args.receipt)
    suite=runpy.run_path(str(HERE/'run.py'))
    transport=suite['verify_transport'](r['transport_cases'])
    assert r['http_status']=='passed' and transport==json.loads((out/'transport-cases.json').read_text())
    assert (out/'transport.pprof').stat().st_size>0
    for path,seal in r['transport_manifests'].items():
        assert Path(path).stat().st_size==seal['bytes'] and hashlib.sha256(Path(path).read_bytes()).hexdigest()==seal['sha256']
    for row in transport:
        m=json.loads((out/f"manifest-{row['chunk_bytes']}.json").read_text())
        assert m['SHA256']==row['SHA256'] and m['Bytes']==row['bytes'] and len(m['Chunks'])==row['source']['FetchCalls']
    result=dict(status=status,job_id=r['job_id'],revision=r['revision'],local_cases=len(local),HTTP_range_cases=len(ranges),transport_cases=transport,controller_seconds=r['elapsed_seconds'],scope=r['scope'])
    (out/'analysis.json').write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(result,indent=2))
