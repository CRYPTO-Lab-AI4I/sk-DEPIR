#!/usr/bin/env python3
"""Tiny CPU-only policy/oracle checks; allocated job retains all GPU validation."""
import datetime
import hashlib
import json
import os
from pathlib import Path
import subprocess

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]

def main():
    out = HERE / 'local-preflight.json'
    assert not out.exists()
    env = dict(os.environ, GOTOOLCHAIN='local', GOCACHE='/tmp/sk-depir-go-cache',
               GOPROXY='off', GOSUMDB='off', GOMAXPROCS='2', CGO_ENABLED='1',
               CGO_CXXFLAGS='-O2 -g -DLIFTRS_FIELD_SHORTCUTS=0 -DLIFTRS_PRODUCT_BITS=4 -DLIFTRS_FIELD_CLMUL=0')
    go = ROOT / '.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go'
    source = ROOT / 'encoding/liftrs-shared/streaming_coupled_profile_test.go'
    record = dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),
                  source_sha256=hashlib.sha256(source.read_bytes()).hexdigest(),
                  scope='Tiny direct-Go convolution and owner policy checks;not GPU or performance validation.', commands=[])
    for policy in ('portable', 'clmul'):
        env['PIR_COUPLED_CPU_ARITHMETIC'] = policy
        cmd = [str(go), 'test', '-tags', 'liftrs_cpp', './encoding/liftrs-shared',
               '-run', '^TestStreamingCoupledFixtureReference$', '-count=1', '-timeout=10s']
        completed = subprocess.run(cmd, cwd=ROOT, env=env, text=True, capture_output=True, timeout=20)
        record['commands'].append(dict(policy=policy, command=cmd, exit_code=completed.returncode,
                                       stdout=completed.stdout, stderr=completed.stderr))
        if completed.returncode:
            out.write_text(json.dumps(record, indent=2) + '\n')
            raise RuntimeError(completed.stderr + completed.stdout)
    out.write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps(dict(status='passed', results=str(out))))

if __name__ == '__main__':
    main()
