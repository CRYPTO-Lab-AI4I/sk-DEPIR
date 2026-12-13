#!/usr/bin/env python3
"""CPU-only post-run source/file/output audit; no numerical encoding."""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import resource
import signal
import runpy
import subprocess
import time
import sys

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
LIMITS=dict(CPU_cores=4,requested_host_GiB=16,address_space_GiB=4,GPUs=0,
    worker_seconds=480,kill_grace_seconds=15,scheduler_seconds=600)
FILES=('experiments/streaming-s16-gpu/verify.py','experiments/streaming-s16-gpu/verify.sbatch','experiments/streaming-s16-gpu/analyze.py',
       'experiments/streaming-client-cli/analyze.py','experiments/streaming-s16-gpu/run.py')

def audit_target(here,receipt_name="submission.json"):
    """Use the selected experiment receipt, without permitting path escape."""
    assert Path(receipt_name).name==receipt_name and receipt_name not in ('','.','..')
    receipt=json.loads((here/receipt_name).read_text())
    name=receipt['name']
    assert str(receipt['job_id']).isdigit() and name not in ('','.','..') and Path(name).name==name
    return receipt,here/'runs'/name/'analysis.json'

def run_analyzer(here,args):
    """Keep audit flags out of backend-specific analyzers, restoring caller argv."""
    saved=sys.argv
    try:
        sys.argv=[str(here/'analyze.py'),*args]
        runpy.run_path(str(here/'analyze.py'),run_name='__main__')
    finally:
        sys.argv=saved


def resolve_revision(value):
    """Resolve once before checking files; later HEAD changes cannot alter identity."""
    revision=subprocess.check_output(['git','rev-parse','--verify',value+'^{commit}'],cwd=ROOT,text=True).strip()
    if len(revision) not in (40,64) or any(c not in '0123456789abcdef' for c in revision):
        raise ValueError('invalid resolved audit revision')
    return revision


def main(here=HERE,files=FILES,*,receipt_name="submission.json",output_name="verification",analyzer_args=()):
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--revision');parser.add_argument('--check',action='store_true')
    args=parser.parse_args()
    if args.check:
        print(json.dumps(LIMITS));return
    if not args.revision:parser.error('pinned audit revision required')
    requested_revision=args.revision
    args.revision=resolve_revision(requested_revision)
    resource.setrlimit(resource.RLIMIT_AS,(4<<30,4<<30))
    receipt,analysis=audit_target(here,receipt_name)
    assert Path(output_name).name==output_name and output_name not in ('','.','..')
    out=here/output_name;out.mkdir(exist_ok=False)
    began=time.monotonic()
    record=dict(status='running',job_id=os.environ['SLURM_JOB_ID'],benchmark_job_id=receipt['job_id'],
        revision=args.revision,requested_revision=requested_revision,limits=LIMITS,started_utc=datetime.datetime.now(datetime.timezone.utc).isoformat())
    def save():
        record['elapsed_seconds']=time.monotonic()-began
        (out/'results.json').write_text(json.dumps(record,indent=2)+'\n')
    save()
    def stop(*_):
        raise InterruptedError('verification deadline or termination; partial evidence retained')
    signal.signal(signal.SIGTERM,stop)
    try:
        record['audit_source_sha256']={}
        for name in files:
            expected=subprocess.check_output(['git','show',args.revision+':'+name],cwd=ROOT)
            assert (ROOT/name).read_bytes()==expected,'audit source changed: '+name
            record['audit_source_sha256'][name]=hashlib.sha256(expected).hexdigest()
        print(json.dumps(dict(phase='audit',event='started',utc=record['started_utc'],benchmark_job_id=receipt['job_id'])),flush=True)
        run_analyzer(here,analyzer_args)
        record['analysis_sha256']=hashlib.sha256(analysis.read_bytes()).hexdigest()
        record['status']='passed'
    except BaseException as error:
        record.update(status='failed',error=repr(error));raise
    finally:
        record['peak_RSS_bytes']=resource.getrusage(resource.RUSAGE_SELF).ru_maxrss*1024
        save();print(json.dumps(record),flush=True)

if __name__=='__main__':main()
