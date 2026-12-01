#!/usr/bin/env python3
"""Review84718's partial pass/failure;never infer full feasibility from enumeration."""
import gzip
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))
P=HERE/'runs/full-01'
receipt=json.loads((HERE/'submission.json').read_text())
# submission.json may later refer to a retry; retain the immutable first receipt.
first=HERE/'submission-full-01.json'
if first.exists(): receipt=json.loads(first.read_text())
r=json.loads((P/'results.json').read_text())
assert r['job_id']==receipt['job_id']=='84718' and r['status']=='failed'
with tempfile.TemporaryDirectory() as temporary:
    source=BASE['snapshot'](r['revision'],Path(temporary))
assert source==r['source_sha256']
commands={c['label']:c for c in r['commands']}
assert all(commands[name]['exit_code']==0 for name in ('cuda-build','command-build','config-s8','node-preflight','s8','config-s18'))
assert commands['s18']['exit_code']==2
cache=Path(r['cache'])
expected=runpy.run_path(str(HERE.parent/'distributed-host-admission/reference.py'))['REFERENCE']
publication=json.loads((cache/'s8/s8-publication.json').read_text())
assert publication==r['s8_publication'] and publication['identity_verified'] is True
assert publication['header']==expected['header']
for item in publication['files']:
    assert item==expected['files'][item['name']]
    payload=(cache/'s8'/item['name']).read_bytes()
    assert len(payload)==item['bytes'] and hashlib.sha256(payload).hexdigest()==item['sha256']

def lines(name):
    path=P/name
    if path.exists():
        with path.open() as stream: yield from stream
    else:
        with gzip.open(str(path)+'.gz','rt') as stream: yield from stream

workers=[]
for rank in range(16):
    peak=0;last=0;completed=False;admitted=None;rows=0
    for line in lines(f's18-{rank}.stdout.log'):
        row=json.loads(line);rows+=1;peak=max(peak,row.get('peak_rss_bytes',0))
        if row.get('phase')=='local-good-monomials':
            assert row['rank']==rank and row['total']==1<<32
            assert row['completed']>=last;last=row['completed'];completed=last==1<<32
        if row.get('kind')=='host-phase-admission' and row['inventory']['phase']=='discovery':
            admitted=row['inventory']['named_bytes']
    error=''.join(lines(f's18-{rank}.stderr.log'))
    assert completed and admitted and 'SIGSEGV' in error and 'discoverRankSupport' in error
    assert (P/f's8-{rank}.pprof').stat().st_size>0
    workers.append(dict(rank=rank,enumerated=last,logged_peak_RSS_GiB=peak/(1<<30),
        discovery_named_GiB=admitted/(1<<30),raw_progress_rows=rows,
        s18_profile_bytes=(P/f's18-{rank}.pprof').stat().st_size))
assert sum(w['enumerated'] for w in workers)==1<<36
assert not (cache/'s18/s18-checkpoint-source.json').exists()
assert not (cache/'s18/s18-publication.json').exists()
result=dict(status='partial pass;fulls18 failed',job_id='84718',revision=r['revision'],
 source_files_verified=len(source),controller_seconds=r['elapsed_seconds'],
 s8_seconds=commands['s8']['seconds'],s18_failed_seconds=commands['s18']['seconds'],
 s8_canonical_native_match=True,workers=workers,
 maximum_logged_enumeration_RSS_GiB=max(w['logged_peak_RSS_GiB'] for w in workers),
 reason='Default s17 lookup constructor returned nil at s18;dereferenced before GPU discovery initialization',
 checkpoints='No fulls18 source/root/Newton checkpoint;empty publication reservations retained',
 profile_limitation='All16s18 CPU profiles are empty after fatal signal;s8 profiles preserved',
 memory_scope='Enumeration only;no evidence for full GPU/discovery/root/Newton peak or safe four-node packing')
(P/'analysis.json').write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps({k:v for k,v in result.items() if k!='workers'},indent=2))
