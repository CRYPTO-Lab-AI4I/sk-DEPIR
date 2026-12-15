#!/usr/bin/env python3
"""Calibrate complete component costs and exercise RAM-selected CPU/GPU clients."""
import hashlib
import json
from pathlib import Path
import runpy
import sys

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-client-s10/run.py'))
CLI=PREVIOUS['CLI']
CONFIG=dict(PREVIOUS['CONFIG'],backends=['cpu','cuda'],fixture_checks='^TestStreaming(Runtime(Model.*|Ranking|Admission)|TransformClock|PublicRecovery|Resident(Extent|Failures|FlushError|Admission|PackedRegion))$',
    schedules=[dict(prefix=label+'-',backends=[backend],gpu_blocks=backend=='cuda',cuda_library='libliftrs-cuda.so',disk_mode='reuse',record_packing='byte',field_packing='byte',taylor_reads='coalesced',resident_bytes=full,prefix_resident_bytes=prefix)
               for label,prefix,full in [('baseline',0,0),('full',1572864,3145728),('half',786432,1572864)] for backend in ('cpu','cuda')])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE
PHASES=('prefix-P-forward','prefix-message-forward','prefix-inverse','full-forward','full-inverse')
ENVIRONMENT='HPC-H200/4workers/warm-NFS/profiled/api-total'


def components(fresh):
    result=fresh['result']
    clocks=result['Encoding']['Coefficients']['Transforms']
    assert tuple(x['Phase'] for x in clocks)==PHASES
    assert all(x['Seconds']>0 for x in clocks)
    t={x['Phase']:x['Seconds'] for x in clocks}
    fixed=result['TotalSeconds']-sum(t.values())
    assert fixed>=0
    return fixed,dict(ResidentBytes=fresh['plan']['Options']['Prefix'].get('ResidentBytes',0),ForwardSeconds=(t[PHASES[0]]+t[PHASES[1]])/2,InverseSeconds=t[PHASES[2]]),dict(ResidentBytes=fresh['plan']['Options']['Full'].get('ResidentBytes',0),ForwardSeconds=t[PHASES[3]],InverseSeconds=t[PHASES[4]])


def make_model(rows,revision):
    cases=[]
    for backend in ('cpu','cuda'):
        by={x['label']:x['fresh'] for x in rows if x['backend']==backend}
        baseline,full=by['baseline-'+backend],by['full-'+backend]
        fixed,p0,f0=components(baseline)
        _,p1,f1=components(full)
        cases.append(dict(Header=baseline['plan']['Header'],Options=baseline['plan']['Options'],FixedSeconds=fixed,Prefix=[p0,p1],Full=[f0,f1],Provenance=f'{revision}/baseline+full-{backend}/complete-s10',Uncertainty='One profiled complete run per endpoint;interpolation only at exact geometry/settings;fixed costs may vary,no statistical bound'))
    return dict(Version=1,Boundary='api-total',Environment=ENVIRONMENT,Cases=cases)


def verify_components(rows):
    assert len(rows)==6
    for row in rows:
        components(row['fresh'])
        assert row['fresh']['result']['Encoding']==row['reuse']['result']['Encoding']
    return rows


def workload(run,source,cache,out,record,env,go):
    CLI['workload'](run,source,cache,out,record,env,go)
    verify_components(record['cases'])
    model=make_model(record['cases'],record['revision'])
    modelpath=out/'runtime-model.json';modelpath.write_text(json.dumps(model,indent=2)+'\n')
    invoke=source/'experiments/streaming-client-cli/invoke.py'
    record['selected']=[]
    for backend in ('cpu','cuda'):
        recipe=json.loads((out/f'baseline-{backend}-recipe.json').read_text())
        session=cache/'data'/('selected-'+backend+'-session')
        recipe['files']['Directory']=str(session)
        path=out/f'selected-{backend}-recipe.json';path.write_text(json.dumps(recipe,indent=2)+'\n')
        flags=['-runtime-model',str(modelpath),'-runtime-environment',ENVIRONMENT,'-ram-bytes',str(1<<30),'-ram-headroom-bytes',str((1<<30)-(32<<20))]
        outputs={}
        for mode,executable,args in [('dry',cache/'pir-encode-ordinary',['-dry-run',*flags]),('fresh',cache/'pir-encode',flags)]:
            target=out/f'selected-{backend}-{mode}.json'
            profile=[] if mode=='dry' else ['-profile',str(out/f'selected-{backend}-{mode}.pprof')]
            run(f'selected-{backend}-{mode}',[sys.executable,invoke,target,executable,'-config',path,*args,*profile],source,300)
            outputs[mode]=json.loads(target.read_text())
        assert outputs['dry']['plan']==outputs['fresh']['plan']
        fresh=outputs['fresh'];ranking=fresh['runtime_ranking']
        assert ranking['Choices'] and ranking['Choices'][0]['Plan']==fresh['plan']
        assert fresh['result']['SHA256']==record['fixture']['output_sha256']
        components(fresh)
        # Recovery uses the resolved selected options, without reranking changed
        # runtime noise or requiring numerical/CUDA initialization.
        recipe['options']=fresh['plan']['Options']
        resolved=out/f'selected-{backend}-resolved.json';resolved.write_text(json.dumps(recipe,indent=2)+'\n')
        target=out/f'selected-{backend}-reuse.json'
        run(f'selected-{backend}-reuse',[sys.executable,invoke,target,cache/'pir-encode-ordinary','-config',resolved,'-resume','-profile',out/f'selected-{backend}-reuse.pprof'],source,300)
        outputs['reuse']=json.loads(target.read_text())
        assert outputs['reuse']['result']['Recovered'] and outputs['reuse']['result']['BackendSetupSeconds']==0
        assert outputs['reuse']['result']['Encoding']==fresh['result']['Encoding']
        expected=record['fixture']['output_sha256']
        with (session/'encoded.bin').open('rb') as stream:assert hashlib.file_digest(stream,'sha256').hexdigest()==expected
        assert json.loads((session/'commit.json').read_text())==json.loads((session/'output-ready.json').read_text())
        for p in session.iterdir():
            if p.is_file():
                with p.open('rb') as stream:digest=hashlib.file_digest(stream,'sha256').hexdigest()
                record['payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
        record['selected'].append(dict(backend=backend,**outputs))
        (out/'selected.json').write_text(json.dumps(record['selected'],indent=2)+'\n')
    record['model']=model
    record['scope']='Complete s10 CPU/GPU baseline/full/held-out-half retention and model-selected encoding with ordinary dry planning/recovery,independent output oracle,five component clocks,fixed API overhead. Same admitted resources,not full-size calibration,hard RSS enforcement or default promotion.'


if __name__=='__main__':CLI['BASE']['main'](workload)
