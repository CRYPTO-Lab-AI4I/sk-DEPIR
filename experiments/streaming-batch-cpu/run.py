#!/usr/bin/env python3
"""Bounded CPU batch comparison using the existing16-core/16-GiB disk-test ceiling."""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import runpy
import signal
import subprocess
import time

ROOT = Path(__file__).resolve().parents[2]
HERE = Path(__file__).resolve().parent
HELP = runpy.run_path(str(ROOT/'experiments/hpc-cached-s15/run.py'))
GUARD = runpy.run_path(str(ROOT/'experiments/hpc-s16/run.py'))
SNAPSHOT = runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
GIB = 1 << 30
BUDGET = dict(cpus=16, host_GiB=16, rss_GiB=12, go_soft_GiB=8,
              cache_GiB=2, scratch_GiB=4, controller_seconds=1200,
              worker_seconds=600, scheduler_seconds=1800, GPUs=0)


def main(workload=None):
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('name', nargs='?')
    p.add_argument('--revision')
    p.add_argument('--check', action='store_true')
    a = p.parse_args()
    assert BUDGET['worker_seconds'] < BUDGET['controller_seconds'] < BUDGET['scheduler_seconds']
    assert 3*(1 << 18)*16*8 < BUDGET['rss_GiB']*GIB
    if a.check:
        print(json.dumps(BUDGET, sort_keys=True)); return
    if not a.name or not a.name.replace('-', '').isalnum() or not a.revision:
        p.error('fresh name and pinned revision required')
    job = os.environ['SLURM_JOB_ID']
    assert int(os.environ['SLURM_CPUS_PER_TASK']) >= BUDGET['cpus']
    assert int(os.environ['SLURM_MEM_PER_NODE']) >= BUDGET['host_GiB']*1024
    out = HERE/'runs'/a.name; out.mkdir(parents=True, exist_ok=False)
    cache = ROOT/'.cache/liftrs'/HERE.name/a.name; cache.mkdir(parents=True, exist_ok=False)
    scratch = Path('/tmp')/('sk-depir-stream-batch-'+job); scratch.mkdir(exist_ok=False)
    began = time.monotonic()
    record = dict(status='running', job_id=job, revision=subprocess.check_output(['git', 'rev-parse', a.revision+'^{commit}'], cwd=ROOT, text=True).strip(),
                  budget=BUDGET, cache=str(cache), commands=[], started_utc=datetime.datetime.now(datetime.timezone.utc).isoformat())
    def save(): (out/'results.json').write_text(json.dumps(record, indent=2)+'\n')
    def event(phase, kind, **fields):
        row=dict(utc=datetime.datetime.now(datetime.timezone.utc).isoformat(), phase=phase,
                 event=kind, elapsed_seconds=time.monotonic()-began, **fields)
        with (out/'progress.jsonl').open('a') as f: f.write(json.dumps(row)+'\n')
        print(json.dumps(row), flush=True)
    def stop(*_): raise InterruptedError('termination signal;results/profile retained when flushed')
    signal.signal(signal.SIGTERM, stop)
    env=dict(os.environ, GOTOOLCHAIN='local', GOPROXY='off', GOSUMDB='off',
             GOPATH=str(ROOT/'.cache/liftrs/toolchains/gopath'), GOCACHE=str(scratch/'go-cache'),
             TMPDIR=str(scratch), CGO_ENABLED='1', CC='gcc', CXX='g++',
             GOMAXPROCS='16', GOFLAGS='-p=2', GOMEMLIMIT=str(8*GIB))
    def run(label, command, cwd, deadline):
        start=time.monotonic(); peak=0; last=start; reason=None
        event(label, 'started', command=list(map(str, command)))
        with (out/(label+'.log')).open('w') as f:
            child=subprocess.Popen(list(map(str, command)),cwd=cwd,env=env,stdout=f,stderr=subprocess.STDOUT,start_new_session=True)
            try:
                while child.poll() is None:
                    peak=max(peak, HELP['group_rss'](child.pid))
                    if peak>BUDGET['rss_GiB']*GIB: reason='RSS guard'
                    if GUARD['tree_bytes'](cache)>BUDGET['cache_GiB']*GIB or GUARD['tree_bytes'](scratch)>BUDGET['scratch_GiB']*GIB: reason='storage guard'
                    if GUARD['mem_available']()<16*GIB: reason='node headroom'
                    if time.monotonic()-start>deadline or time.monotonic()-began>BUDGET['controller_seconds']: reason='deadline'
                    if reason: raise RuntimeError(reason)
                    if time.monotonic()-last>=30:
                        event(label,'resource-observation',rss_bytes=peak,scope='not work progress;see worker vector counters;build has no work-count ETA')
                        last=time.monotonic()
                    time.sleep(1)
            finally:
                if child.poll() is None: GUARD['stop_group'](child)
                record['commands'].append(dict(label=label,command=list(map(str,command)),seconds=time.monotonic()-start,exit_code=child.returncode,peak_RSS_bytes=peak,guard=reason)); save()
        if child.returncode: raise RuntimeError(label+' failed')
        event(label,'completed')
    save()
    try:
        assert GUARD['mem_available']()>=32*GIB, 'initial shared-node memory headroom'
        source=scratch/'source'; source.mkdir()
        record['source_sha256']=SNAPSHOT(record['revision'],source); save()
        go=ROOT/'.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go'
        if workload is not None:
            workload(run, source, cache, out, record, env, go)
        else:
            binary=cache/'batch-cpu'
            run('build',[go,'build','-tags','liftrs_cpp','-o',binary,'./experiments/streaming-batch-cpu'],source,420)
            assert binary.is_file() and os.access(binary,os.X_OK)
            run('batch',[binary,'-cpuprofile',out/'cpu.pprof'],source, BUDGET['worker_seconds'])
            rows=[json.loads(line) for line in (out/'batch.log').read_text().splitlines()]
            assert rows[-1]['stage']=='suite' and rows[-1]['event']=='passed'
            cases=[r for r in rows if r['event']=='verified']
            assert [r['s'] for r in cases]==[16,18]
            assert all(r['inverse_matches'] and r['vectors']==16 for r in cases)
            assert (out/'cpu.pprof').stat().st_size>0
            record['cases']=cases
            run('profile',[go,'tool','pprof','-top','-nodecount=20',binary,out/'cpu.pprof'],source,60)
            record['binary_sha256']=hashlib.sha256(binary.read_bytes()).hexdigest()
        record['status']='passed'
    except BaseException as error:
        record.update(status='failed',error=repr(error)); event('suite','failed',error=repr(error)); raise
    finally:
        record['elapsed_seconds']=time.monotonic()-began; save()
        # Binaries, source snapshots, profiles and partial results are preserved.


if __name__ == '__main__': main()
