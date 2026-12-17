#!/usr/bin/env python3
"""Ordinary-build per-owner ABI and independent arithmetic proofs;no encoding."""
import datetime
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

def main():
    out=HERE/'local-preflight.json';assert not out.exists()
    sources=['encoding/liftrs-cpp/binary_clmul.hpp','encoding/liftrs-cpp/transform.hpp','encoding/liftrs-cpp/wide_api.cpp','encoding/liftrs-cpp/wide_api.h','encoding/liftrs-cpp/canonical_api.cpp','encoding/liftrs-cpp/canonical_api.h','experiments/streaming-runtime-arithmetic/check_api.cpp','experiments/streaming-arithmetic/check.cpp','experiments/streaming-arithmetic/oracle.hpp','experiments/streaming-field-clmul/check.cpp']
    result=dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),revision=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),source_sha256={p:hashlib.sha256((ROOT/p).read_bytes()).hexdigest()for p in sources},compiler=subprocess.check_output(['g++','--version'],text=True),commands=[],scope='Ordinary C++ build,per-owner runtime policy ABI/mixed lifetime and exhaustive/wide/table proofs;no encoding/GPU allocation/performance claim.')
    def run(cmd):
        p=subprocess.run(cmd,cwd=ROOT,text=True,capture_output=True,timeout=15)
        result['commands'].append(dict(command=cmd,exit_code=p.returncode,stdout=p.stdout,stderr=p.stderr));assert p.returncode==0,p.stderr
    with tempfile.TemporaryDirectory(prefix='depir-runtime-proof-',dir='/tmp')as tmp:
        binary=str(Path(tmp)/'api')
        run(['g++','-std=c++17','-O2','-pthread','-I',str(ROOT),'experiments/streaming-runtime-arithmetic/check_api.cpp','encoding/liftrs-cpp/wide_api.cpp','encoding/liftrs-cpp/canonical_api.cpp','-o',binary]);run([binary])
        for name,source in (('small','experiments/streaming-field-clmul/check.cpp'),('wide','experiments/streaming-arithmetic/check.cpp')):
            binary=str(Path(tmp)/name)
            run(['g++','-std=c++17','-O2','-I',str(ROOT),source,'-o',binary])
            for mode in ('0','1'):run([binary,mode])
    out.write_text(json.dumps(result,indent=2)+'\n');print(json.dumps(dict(status='passed',results=str(out))))

if __name__=='__main__':main()
