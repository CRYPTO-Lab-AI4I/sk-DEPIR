#!/usr/bin/env python3
"""Bounded local arithmetic/dispatch/metadata proof;not encoding performance."""
import argparse
import datetime
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--output',default='local-preflight.json');args=p.parse_args()
    assert Path(args.output).name==args.output and args.output.endswith('.json')
    out=HERE/args.output
    assert not out.exists(),'preserve prior preflight'
    sources=['experiments/streaming-field-clmul/check.cpp','experiments/streaming-arithmetic/check.cpp','experiments/streaming-arithmetic/oracle.hpp','experiments/streaming-product-tables/inventory.cpp','encoding/liftrs-cpp/binary_clmul.hpp','encoding/liftrs-cpp/transform.hpp','encoding/liftrs-cpp/arithmetic.hpp','encoding/liftrs-cpp/prepare_plan.hpp','encoding/liftrs-cpp/plan.hpp']
    result=dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),revision=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),source_sha256={p:hashlib.sha256((ROOT/p).read_bytes()).hexdigest()for p in sources},compiler=subprocess.check_output(['g++','--version'],text=True),commands=[],scope='HPC login exhaustive/sampled arithmetic and fallback proofs plus metadata-only admission;no encoding/grid/GPU allocation or runtime projection.')
    with tempfile.TemporaryDirectory(prefix='depir-clmul-proof-',dir='/tmp')as tmp:
        for mode in (0,1):
            flags=['g++','-std=c++17','-O2','-I',str(ROOT),'-DLIFTRS_FIELD_SHORTCUTS=1','-DLIFTRS_PRODUCT_BITS=4',f'-DLIFTRS_FIELD_CLMUL={mode}']
            for label,source in (('exhaustive','experiments/streaming-field-clmul/check.cpp'),('wide','experiments/streaming-arithmetic/check.cpp'),('inventory','experiments/streaming-product-tables/inventory.cpp')):
                binary=Path(tmp)/f'{label}-{mode}'
                for cmd in (flags+[source,'-o',str(binary)],[str(binary)]):
                    p=subprocess.run(cmd,cwd=ROOT,text=True,capture_output=True,timeout=10)
                    result['commands'].append(dict(command=cmd,exit_code=p.returncode,stdout=p.stdout,stderr=p.stderr))
                    assert p.returncode==0,p.stderr
    out.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(status='passed',results=str(out))))

if __name__=='__main__':main()
