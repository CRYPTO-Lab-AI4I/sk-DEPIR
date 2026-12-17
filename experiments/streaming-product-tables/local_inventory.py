#!/usr/bin/env python3
"""Bounded metadata admission and independent table oracle,not encoding timing."""
import datetime
import hashlib
import json
from pathlib import Path
import subprocess
import tempfile
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

def main():
    out=HERE/'local-inventory.json'
    assert not out.exists(),'preserve previous inventory'
    paths=['experiments/streaming-product-tables/inventory.cpp','experiments/streaming-arithmetic/check.cpp','encoding/liftrs-cpp/transform.hpp','encoding/liftrs-cpp/arithmetic.hpp','encoding/liftrs-cpp/prepare_plan.hpp','encoding/liftrs-cpp/plan.hpp']
    record=dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),revision=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),source_sha256={p:hashlib.sha256((ROOT/p).read_bytes()).hexdigest()for p in paths},compiler=subprocess.check_output(['g++','--version'],text=True),commands=[],scope='HPC login metadata-only admission and independent scalar/table proof,no field grid/encoding/GPU allocation;setup microtimes are advisory,not client latency.')
    with tempfile.TemporaryDirectory(prefix='depir-table-inventory-',dir='/tmp')as tmp:
        for bits in (4,8):
            flags=['g++','-std=c++17','-O2','-I',str(ROOT),'-DLIFTRS_FIELD_SHORTCUTS=1',f'-DLIFTRS_PRODUCT_BITS={bits}']
            for label,source in (('inventory','experiments/streaming-product-tables/inventory.cpp'),('oracle','experiments/streaming-arithmetic/check.cpp')):
                binary=Path(tmp)/f'{label}-{bits}'
                for cmd in (flags+[source,'-o',str(binary)],[str(binary)]):
                    p=subprocess.run(cmd,cwd=ROOT,text=True,capture_output=True,timeout=10)
                    record['commands'].append(dict(command=cmd,exit_code=p.returncode,stdout=p.stdout,stderr=p.stderr))
                    assert p.returncode==0,p.stderr
    out.write_text(json.dumps(record,indent=2)+'\n')
    print(json.dumps(dict(status='passed',results=str(out))))

if __name__=='__main__':main()
