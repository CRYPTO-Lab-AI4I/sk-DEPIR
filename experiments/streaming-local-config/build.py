#!/usr/bin/env python3
"""Export explicit local-storage projection configs for the shared range client.

Reuse existing full-anchor options and the transpose-only phase sensitivity.
No numerical execution, hardware detection, new cache curve or measured latency
claim. The caller chooses one storage scenario; incompatible assumptions are
never ranked as implementation alternatives.
"""
import argparse
import copy
import hashlib
import json
import math
from pathlib import Path
import runpy
import subprocess

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
SENSITIVITY=runpy.run_path(str(ROOT/'experiments/streaming-local-reads/sensitivity.py'))


def make_config(s,backend,ram_gib,state,revision,cuda_path='',disk_gib=0,input_mib=100.,output_mib=100.):
    if s not in (17,18) or backend not in ('cpu','cuda') or state not in ('warm','advised-eviction'):
        raise ValueError('explicit s17/s18,cpu/cuda and measured storage state required')
    if not 16<=ram_gib<=128 or disk_gib<0 or not math.isfinite(input_mib) or not math.isfinite(output_mib) or input_mib<=0 or output_mib<=0:
        raise ValueError('RAM16..128GiB,nonnegative disk cap and positive transfer rates required')
    if backend=='cuda' and not cuda_path:
        raise ValueError('GPU configuration requires an explicit trusted CUDA plugin path')
    source=SENSITIVITY['SOURCE']/f'projection-s{s}-{backend}-compact-16GiB.json'
    config=json.loads(source.read_text())
    selected=[c for c in config['Model']['Cases']if c['Options'].get('CPUArithmetic')=='clmul'
        and c['Options'].get('FieldCodec')=='native' and c['Options'].get('VectorLayout')=='native'
        and not c['Options'].get('ResidentScope')]
    if len(selected)!=1:raise ValueError('unique no-extra-cache anchor required')
    case=copy.deepcopy(selected[0]);options=case['Options']
    total=ram_gib<<30
    headroom=max(2<<30,total//5)
    options['HostBufferLimit']=total-headroom-(256<<20)
    options['CUDAPath']=cuda_path if backend=='cuda' else ''
    for key in ('ResidentScope','ResidentFormat','ResidentBorrow'):options.pop(key,None)
    for phase in ('Prefix','Full'):
        options[phase].pop('ResidentBytes',None)
        options[phase]['TransposeReaders']=0 # Pending97172 integration evidence;do not pre-price new counts.
    raw=SENSITIVITY['main']()
    row=next(r for r in raw['rows']if r['s']==s and r['backend']==backend and r['mode']==state)
    case['LocalSeconds']=row['seconds']-row['unchanged_transport_seconds']
    case['Provenance']+='; local transpose-only replacement97103; '+str(source.relative_to(ROOT))
    case['Uncertainty']=('Projection only:nontranspose costs remain historical NFS anchors;local full-domain '
        'tile/prefix/shuffle transfer unmeasured;no-extra-cache policy,no local cache response or consumer '
        'calibration. Accepted eviction advice is not a cold-device guarantee. Serial readers only.')
    environment=f'projected-HPC-four-workers-local-xfs-s{s}-{state};no-extra-cache;serial-readers'
    model=config['Model'];model['Environment']=environment;model['Cases']=[case]
    for name in ('Code','Message'):model[name]['BytesPerSecond']=int(input_mib*(1<<20))
    model['Upload']['BytesPerSecond']=int(output_mib*(1<<20))
    model['Provenance']=f'Caller-assumed input{input_mib:g}MiB/s,output{output_mib:g}MiB/s;5ms fetch,50ms commit;no overlap'
    model['Uncertainty']='Assumed transport;not measured provider/network performance;historical warm source service may remain inside anchor.'
    config.update(Environment=environment,Revision=revision,Variants=[copy.deepcopy(options)],
        Budget=dict(Memory=dict(TotalBytes=total,HeadroomBytes=headroom),
                    TransportBytes=256<<20,LocalFileBytes=disk_gib<<30),Model=model)
    return config,row,source


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--s',type=int,choices=(17,18),required=True)
    p.add_argument('--ram-gib',type=int,required=True)
    p.add_argument('--backend',choices=('cpu','cuda','both'),default='cpu')
    p.add_argument('--storage-state',choices=('warm','advised-eviction'),default='advised-eviction')
    p.add_argument('--disk-gib',type=int,default=0,help='Combined private work/output cap;0 means caller leaves it unconstrained')
    p.add_argument('--cuda-path',default='',help='Explicit trusted plugin path;required when offering GPU')
    p.add_argument('--input-mib-per-second',type=float,default=100.)
    p.add_argument('--output-mib-per-second',type=float,default=100.)
    p.add_argument('--output',type=Path,required=True,help='Fresh directory for trusted range configs and provenance')
    a=p.parse_args()
    revision=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip()
    backends=('cpu','cuda')if a.backend=='both'else(a.backend,)
    prepared=[make_config(a.s,b,a.ram_gib,a.storage_state,revision,a.cuda_path,a.disk_gib,
                         a.input_mib_per_second,a.output_mib_per_second)for b in backends]
    a.output.mkdir(parents=True,exist_ok=False)
    manifest=dict(scope='Explicit local transpose-only projection configs,not calibrated fastest arbitrary-hardware policies.',
        revision=revision,environment=prepared[0][0]['Environment'],configurations=[],sources={},
        limitations=['CPU reference4 HPC workers;GPU reference1H200,not consumer hardware.',
            'No extra application cache is offered;more RAM does not invent a local cache speedup.',
            'Serial readers until pending integration evidence is verified;no new default.',
            'Streamed final output retains internal random-access private work files.'])
    evidence=[SENSITIVITY['STRIDE'],Path(__file__),ROOT/'experiments/streaming-local-reads/sensitivity.py']
    for config,row,source in prepared:
        backend=config['Variants'][0]['Backend'];name=f's{a.s}-{backend}.json'
        (a.output/name).write_text(json.dumps(config,indent=2)+'\n')
        manifest['configurations'].append(dict(path=name,backend=backend,
            local_seconds=config['Model']['Cases'][0]['LocalSeconds'],transpose_ledger=row['local_transpose']))
        evidence.append(source)
    for source in evidence:
        manifest['sources'][str(source.relative_to(ROOT))]=hashlib.sha256(source.read_bytes()).hexdigest()
    (a.output/'manifest.json').write_text(json.dumps(manifest,indent=2)+'\n')
    print(json.dumps(dict(output=str(a.output),environment=manifest['environment'],configurations=[r['path']for r in manifest['configurations']]),indent=2))


if __name__=='__main__':main()
