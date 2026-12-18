#!/usr/bin/env python3
"""Transpose-only storage sensitivity; hold all other full-anchor costs fixed.

No NFS cache response or whole-component speed ratio is used. This is an explicit
cost hypothesis, not a local-client calibration or fastest RAM configuration.
"""
import json
from pathlib import Path

ROOT=Path(__file__).resolve().parents[2]
SOURCE=ROOT/'experiments/streaming-phase-forecast/runs/phases-01/runs/native'
STRIDE=ROOT/'experiments/streaming-local-stride/runs/stride-01/analysis.json'
ANCHORS=dict(cpu='experiments/streaming-s17-candidate/runs/cpu-01/candidate-cpu-fresh.json',
             cuda='experiments/streaming-s17-candidate/runs/cuda-01/candidate-cuda-fresh.json')


def transpose_cost(n,k,edge,sample,shuffle_sample=None):
    prefix=1<<(2*k-2).bit_length()
    assert prefix<=n and prefix>=4
    # Three prefix FFTs and two full FFTs, each with two square-tile transposes.
    pairs=(6*prefix+4*n)/(2*edge*edge)
    tile=(sample['read_seconds']+sample['layout_seconds']+sample['write_seconds'])*pairs
    dim=prefix.bit_length()-1
    rectangular=bool(dim%2)
    # Each rectangular transpose adds a full row-shuffle read/write pass.
    # Reuse strided per-byte cost as a proxy for these much larger row requests;
    # their different request size/cycle locality is explicitly unmeasured.
    shuffle_sample=sample if shuffle_sample is None else shuffle_sample
    shuffle=6*prefix/(2*edge*edge)*(shuffle_sample['read_seconds']+shuffle_sample['write_seconds'])if rectangular else 0.
    return dict(prefix_elements=prefix,tile_pair_equivalents=pairs,tile_seconds=tile,
        shuffle_proxy_seconds=shuffle,seconds=tile+shuffle,
        caveat='Whole-domain pair/locality,diagonal tiles,prefix geometry and large-row shuffle transfer unmeasured;no per-tile fsync in phase.')


def main():
    analysis=json.loads(STRIDE.read_text());assert analysis['status']=='verified'
    result=[]
    for s in (17,18):
        for backend in ('cpu','cuda'):
            config=json.loads((SOURCE/f'projection-s{s}-{backend}-compact-16GiB.json').read_text())
            cases=[c for c in config['Model']['Cases']if c['Options'].get('CPUArithmetic')=='clmul'
                   and c['Options'].get('FieldCodec')=='native'and c['Options'].get('VectorLayout')=='native'
                   and not c['Options'].get('ResidentScope')]
            assert len(cases)==1
            base=cases[0];header=base['Header']
            anchor=json.loads((ROOT/ANCHORS[backend]).read_text())['result']
            old_transpose=anchor['Encoding']['Coefficients']['Transpose']/1e9*(4.**(s-17)*s/17)
            assert 0<old_transpose<base['LocalSeconds']
            transport=sum(base[name]['Bytes']/config['Model'][service]['BytesPerSecond']+base[name]['Calls']*config['Model'][service]['CallSeconds']
                          for name,service in (('Code','Code'),('Message','Message'),('Upload','Upload')))+config['Model']['CommitSeconds']
            for mode in ('warm','advised-eviction'):
                observed=next(r for r in analysis['rows']if r['s']==s and r['mode']==mode)
                sample={k:sum(v[k]for v in observed['samples'])/2 for k in ('read_seconds','layout_seconds','write_seconds')}
                cost=transpose_cost(header['N'],header['K'],2048,sample)
                seconds=base['LocalSeconds']-old_transpose+cost['seconds']+transport
                result.append(dict(s=s,backend=backend,mode=mode,seconds=seconds,
                    anchor_no_cache_complete_seconds=base['LocalSeconds']+transport,
                    removed_nfs_transpose_seconds=old_transpose,local_transpose=cost,
                    unchanged_nontranspose_local_seconds=base['LocalSeconds']-old_transpose,
                    unchanged_transport_seconds=transport,cache_response='none;no NFS curve transferred',
                    scope='No-extra-cache transpose-only sensitivity;nontranspose setup/compute/I/O/output remain NFS-derived. Not RAM-optimized/full local performance or a conservative bound.'))
    return dict(source_job='97103',rows=result,scope='Conditional phase replacement,not application configuration selection or measured full encoding.')


if __name__=='__main__':print(json.dumps(main(),indent=2))
