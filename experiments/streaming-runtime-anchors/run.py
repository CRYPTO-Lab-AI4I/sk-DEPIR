#!/usr/bin/env python3
"""Export existing full s16/s17 API totals as exact,non-interpolating anchors."""
import argparse
import datetime
import hashlib
import json
import math
import os
from pathlib import Path
import subprocess
import time

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
SOURCES=(
 'experiments/streaming-s16-blocks/runs/paired-01/cpu-blocks-cuda-fresh.json',
 'experiments/streaming-s16-blocks/runs/paired-01/gpu-blocks-cuda-fresh.json',
 'experiments/streaming-s17-candidate/runs/cpu-01/candidate-cpu-fresh.json',
 'experiments/streaming-s17-candidate/runs/cuda-01/candidate-cuda-fresh.json',
 'experiments/streaming-s17-gpu/runs/native-gpu-blocks-01/native-gpu-blocks-cuda-fresh.json',
)
ENVIRONMENT='HPC-historical/4workers/H200/warm-NFS/profiled/api-total'


def export():
    cases=[];inputs={}
    for name in SOURCES:
        raw=(ROOT/name).read_bytes();sha=hashlib.sha256(raw).hexdigest();inputs[name]=sha
        r=json.loads(raw);result=r['result'];p=result['Plan']
        assert r['mode']=='encoded' and not result['Recovered'] and p==r['plan']
        assert p['Options']['Workers']==4 and p['Header']['Spec']['FieldDegree'] in (16,17)
        seconds=result['TotalSeconds'];assert math.isfinite(seconds) and seconds>0
        cases.append(dict(Header=p['Header'],Options=p['Options'],APITotalSeconds=seconds,FixedSeconds=0,Prefix=None,Full=None,Provenance=f'{name}/sha256:{sha}/producer:{r["implementation_revision"]}',Uncertainty='One historical profiled complete API measurement;exact options/header only,no retention/worker/hardware interpolation or new implementation timing validation'))
    return dict(Version=1,Boundary='api-total',Environment=ENVIRONMENT,Cases=cases),inputs


def main():
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('--name',default='anchors-01');args=parser.parse_args()
    assert args.name.replace('-','').isalnum()
    out=HERE/'runs'/args.name;out.mkdir(parents=True,exist_ok=False)
    started=time.monotonic();model,inputs=export()
    (out/'runtime-model.json').write_text(json.dumps(model,indent=2)+'\n')
    r=dict(status='running',revision=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),started_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),input_sha256=inputs)
    def save():(out/'results.json').write_text(json.dumps(r,indent=2)+'\n')
    save()
    try:
        go=ROOT/'.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go'
        env=dict(os.environ,GOCACHE='/tmp/sk-depir-go-cache',GOTOOLCHAIN='local',CGO_ENABLED='0',GOMAXPROCS='2',GOPROXY='off',GOSUMDB='off')
        cmd=[str(go),'test','-json','./encoding/liftrs-shared','-run','^TestStreamingRuntime(HistoricalAnchors|ExactAnchor|IndependentPhases|SavedSelection)$','-count=1','-timeout=15s']
        test=subprocess.run(cmd,cwd=ROOT,env=env,capture_output=True,text=True,timeout=25)
        (out/'tests.jsonl').write_text(test.stdout);(out/'tests.stderr.log').write_text(test.stderr)
        r.update(command=cmd,exit_code=test.returncode);assert test.returncode==0
        r['anchors']=[dict(s=c['Header']['Spec']['FieldDegree'],backend=c['Options']['Backend'],GPUBlocks=c['Options'].get('GPUBlocks',False),field_packing=c['Options'].get('FieldPacking','native'),historical_API_seconds=c['APITotalSeconds'])for c in model['Cases']]
        r.update(status='passed',scope='Offline exact historical model export/planner tests. No new encoding,GPU execution,resource admission or general memory/runtime curve.')
    except BaseException as error:
        r.update(status='failed',error=repr(error));raise
    finally:
        r['elapsed_seconds']=time.monotonic()-started;save()
    print(json.dumps({k:r[k]for k in ('status','revision','anchors','elapsed_seconds')},indent=2))


if __name__=='__main__':main()
