#!/usr/bin/env python3
"""Offline range-cost replay; no encoding, Slurm allocation or network access."""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import subprocess

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
EVIDENCE=ROOT/'experiments/streaming-range-policy/runs/policy-02/budget-cases.json'


def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('name');args=p.parse_args()
    assert args.name.replace('-','').isalnum()
    out=HERE/'runs'/args.name;out.mkdir(parents=True,exist_ok=False)
    cache=ROOT/'.cache/liftrs/streaming-range-model'/args.name;cache.mkdir(parents=True,exist_ok=False)
    revision=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip()
    # The evidence analyzer verifies source/library/payload/output/profile seals.
    checked=subprocess.run(['python3','-B','experiments/streaming-range-policy/analyze.py','--receipt','submission-policy-02.json'],cwd=ROOT,capture_output=True,text=True,timeout=20)
    (out/'evidence-check.log').write_text(checked.stdout+checked.stderr);assert checked.returncode==0
    go=ROOT/'.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go'
    env=dict(os.environ,GOTOOLCHAIN='local',CGO_ENABLED='0',GOMAXPROCS='2',GOPROXY='off',GOSUMDB='off',GOCACHE='/tmp/sk-depir-go-cache',PIR_RANGE_MODEL_EVIDENCE=str(EVIDENCE),PIR_RANGE_MODEL_OUT=str(out))
    cmd=[str(go),'test','./encoding/liftrs-shared','-run','^TestStreamingRange(Model(Composition|Unknown|Validation|Replay)|Traffic(|Large))$','-count=1','-timeout=15s','-v','-cpuprofile='+str(out/'model.pprof'),'-o',str(cache/'range-model.test')]
    c=subprocess.run(cmd,cwd=ROOT,env=env,capture_output=True,text=True,timeout=25)
    (out/'tests.log').write_text(c.stdout+c.stderr);assert c.returncode==0,(c.stdout,c.stderr)
    forecasts=json.loads((out/'forecasts.json').read_text());assert len(forecasts)==8
    for backend in ('cpu','cuda'):
        for capacity in ('low','high'):
            zero,delay=[r for r in forecasts if (r['backend'],r['capacity'])==(backend,capacity)]
            assert abs(delay['choice']['Estimate']['Seconds']-zero['choice']['Estimate']['Seconds']-535*.005)<1e-10
    r=dict(status='passed',revision=revision,recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),command=cmd,exit_code=c.returncode,evidence=str(EVIDENCE),evidence_sha256=hashlib.sha256(EVIDENCE.read_bytes()).hexdigest(),scope='Pure-Go CPU/GPU plan replay and model arithmetic,not CPU/GPU execution or a network benchmark;hypothetical transport and analytical cold-cache input demand,validated against saved CPU/GPU counters.',forecasts=forecasts,profile=str(out/'model.pprof'),binary=str(cache/'range-model.test'))
    (out/'results.json').write_text(json.dumps(r,indent=2)+'\n');print(json.dumps(dict(status='passed',revision=revision,forecast_cases=len(forecasts),results=str(out))))


if __name__=='__main__':main()
