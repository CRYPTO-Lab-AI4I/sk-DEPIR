#!/usr/bin/env python3
"""Validate the real selected metadata plans and grouped counts without hardware."""
import datetime
import hashlib
import json
import os
from pathlib import Path
import runpy
import subprocess
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]

def main():
    out = HERE / 'local-preflight.json'
    assert not out.exists()
    suite = runpy.run_path(str(HERE / 'run.py'))
    plans = suite['select_plans'](json.loads((ROOT / suite['SOURCE_PLANS']).read_text()))
    env = dict(os.environ, GOTOOLCHAIN='local', GOCACHE='/tmp/sk-depir-go-cache',
               GOPROXY='off', GOSUMDB='off', GOMAXPROCS='2', CGO_ENABLED='0')
    go = ROOT / '.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go'
    with tempfile.TemporaryDirectory(prefix='depir-Taylor-plan-', dir='/tmp') as tmp:
        input_path = Path(tmp) / 'plans.json'
        input_path.write_text(json.dumps(plans))
        env['PIR_TAYLOR_TRANSFER_INPUT'] = str(input_path)
        cmd = [str(go), 'test', './encoding/liftrs-shared', '-run',
               '^TestStreaming(TaylorTransfer(Counts|PlanAdmission)|CoalescedTaylor|CoalescedAdmission|SnapshotPadding)$',
               '-count=1', '-timeout=15s']
        completed = subprocess.run(cmd, cwd=ROOT, env=env, text=True, capture_output=True, timeout=25)
    files = ['encoding/liftrs-shared/streaming_taylor.go',
             'encoding/liftrs-shared/streaming_taylor_transfer_test.go',
             'encoding/liftrs-shared/streaming_taylor_transfer_cpp_test.go']
    result = dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),
                  command=cmd, exit_code=completed.returncode, stdout=completed.stdout, stderr=completed.stderr,
                  source_sha256={p: hashlib.sha256((ROOT / p).read_bytes()).hexdigest() for p in files},
                  input_plans=plans, scope='CUDA-free metadata admission,exhaustive/grouped counts,coalesced snapshots and poisoned padding. Native/GPU owners checked in admitted allocation.')
    out.write_text(json.dumps(result, indent=2) + '\n')
    assert completed.returncode == 0, completed.stdout + completed.stderr
    print(json.dumps(dict(status='passed', results=str(out))))

if __name__ == '__main__':
    main()
