#!/usr/bin/env python3
"""One shared input publication,then parallel full CPU/GPU range-client jobs.

The shared guard/snapshot machinery is unchanged. NFS source/sink are outside
node-local client work;no whole code/message/output is copied onto the client.
"""
import argparse
from contextlib import contextmanager
import fcntl
import os
import hashlib
import json
from pathlib import Path
import runpy
import shutil
import subprocess
import sys

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
COPY=runpy.run_path(str(ROOT/'experiments/streaming-hardware-calibration/run.py'))['copy_model_inputs']
PROFILE='experiments/streaming-hardware-calibration/runs/calibration-01/profile.json'
PUBLICATION='experiments/distributed-s18-full-preprocessing/runs/full-03/publication.json'
CODE=ROOT/'.cache/liftrs/distributed-s18-full-preprocessing/full-03/s18/s18-code.bin'
SHA='9cbaa7158f2d74e054d67cc3f84969154cf30ca66af47e12d6651edd6f9358ff'
COMMON=ROOT/'.cache/liftrs/streaming-s18-full/prepare-01/inputs'
ROLE=''


def configure(role):
    global ROLE
    if role not in ('prepare','cpu','cuda'):raise ValueError('explicit role required')
    ROLE=role
    budget=dict(BASE['BUDGET'],GPUs=int(role=='cuda'),cpus=16 if role=='cpu' else 4,
        host_GiB=16 if role=='prepare' else 32,rss_GiB=12 if role=='prepare' else 24,
        cache_GiB=64 if role=='prepare' else 256,scratch_GiB=4 if role=='prepare' else 512,
        worker_seconds=(6 if role=='prepare' else 94)*3600,
        controller_seconds=(7 if role=='prepare' else 99)*3600,
        scheduler_seconds=(8 if role=='prepare' else 100)*3600)
    BASE['main'].__globals__.update(HERE=HERE,BUDGET=budget)
    return budget


def metadata(cache,out):
    """Checkpoint small publication evidence even when a later validation fails."""
    upload=cache/'upload'
    for name in ('selection.json','encoding.json','commit.json','readback.json'):
        p=upload/name
        if p.exists():
            if p.stat().st_size>16<<20:raise ValueError('unexpectedly large metadata')
            shutil.copy2(p,out/name)


def local_ssd_fits(free,reservations,requested=512<<30,headroom=128<<30):
    # Free space already excludes physical blocks. Subtract only promised space
    # that another active run has not allocated yet;avoid double counting it.
    future=sum(max(0,reserved-physical) for reserved,physical in reservations)
    return free>=future+requested+headroom


@contextmanager
def local_ssd_lease(scratch):
    """Cooperate with parallel runs under this UID;Slurm does not reserve /tmp.

    This cannot reserve space against other users. Actual filesystem capacity
    and guarded writes remain authoritative;failed work is retained on SSD.
    """
    directory=Path('/tmp')/('sk-depir-streaming-disk-'+str(os.getuid()));directory.mkdir(mode=0o700,exist_ok=True)
    path=directory/(os.environ['SLURM_JOB_ID']+'.json')
    def blocks(root):return sum(p.stat().st_blocks*512 for p in Path(root).rglob('*') if p.is_file())
    with (directory/'lock').open('a') as lock:
        fcntl.flock(lock,fcntl.LOCK_EX)
        claims=[]
        for old in directory.glob('*.json'):
            record=json.loads(old.read_text())
            try:os.kill(record['pid'],0)
            except ProcessLookupError:old.unlink();continue
            claims.append((record['reserved'],blocks(record['scratch'])))
        if not local_ssd_fits(shutil.disk_usage(scratch).free,claims):
            raise RuntimeError('node-local SSD admission cannot safely reserve two runs')
        with path.open('x') as out:json.dump(dict(pid=os.getpid(),scratch=str(scratch),reserved=512<<30),out)
    try:yield
    finally:
        with (directory/'lock').open('a') as lock:
            fcntl.flock(lock,fcntl.LOCK_EX);path.unlink(missing_ok=True)


def workload(run,source,cache,out,record,env,go):
    guards=BASE['main'].__globals__['GUARD']
    original=guards['tree_bytes']
    scratch=Path(env['TMPDIR'])
    def observed(path):
        size=original(path)
        key='peak_local_logical_bytes' if Path(path)==scratch else 'peak_retained_logical_bytes'
        record[key]=max(record.get(key,0),size)
        return size
    guards['tree_bytes']=observed
    if ROLE=='prepare':return execute(run,source,cache,out,record,env,go)
    with local_ssd_lease(Path(env['TMPDIR'])):
        return execute(run,source,cache,out,record,env,go)


def execute(run,source,cache,out,record,env,go):
    budget=BASE['main'].__globals__['BUDGET']
    assert shutil.disk_usage(cache).free>=768<<30,'shared storage headroom below two outputs/common input'
    assert CODE.is_file() and CODE.stat().st_size==614956862325
    env.update(GOMAXPROCS='4',LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded',
               PIR_COUPLED_CPU_ARITHMETIC='clmul',PIR_COUPLED_FIELD_CODEC='native',
               PIR_COUPLED_TAYLOR_SNAPSHOT='union',PIR_COUPLED_WORKERS=str(budget['cpus']),
               CGO_CXXFLAGS='-O2 -g -DLIFTRS_FIELD_SHORTCUTS=0 -DLIFTRS_PRODUCT_BITS=4 -DLIFTRS_FIELD_CLMUL=0')
    record['role']=ROLE
    record['streaming_io']='4MiB verified NFS range reads;sequential provisional NFS output;node-local SSD private work'
    record['resume']='unfinished transform restart not implemented;partial work retained,not resumable checkpoints'
    run('cpu-hardware',['lscpu'],source,15)
    if ROLE=='cuda':run('gpu-hardware',['nvidia-smi','--query-gpu=name,driver_version,memory.total','--format=csv'],source,15)
    run('filesystem',['df','-T',cache,env['TMPDIR']],source,15)
    binary=cache/'stream-full.test';tags='liftrs_cpp'
    if ROLE=='prepare':
        env['CGO_ENABLED']='0';tags=''
    if ROLE=='cuda':
        tags='liftrs_cpp,liftrs_cuda';library=cache/'libliftrs-cuda.so'
        run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
        record['library_sha256']=hashlib.sha256(library.read_bytes()).hexdigest()
        env['PIR_GPU_PREPARATION_LIBRARY']=str(library)
    build=[go,'test']+(['-tags',tags] if tags else [])+['-c','-o',binary,'./encoding/liftrs-shared']
    run('build',build,source,420)
    # Tiny independent reference/adapter checks precede any full-size mutation.
    quick='^TestStreaming(FullUpload|EncodingCPU|UnionCoefficientsCPU'+('|UnionCoefficientsGPU' if ROLE=='cuda' else '')+')$'
    run('quick-checks',[binary,'-test.run='+quick,'-test.v','-test.timeout=30s'],source,45)
    spec=dict(CodePath=str(CODE),CodeSHA=SHA,Common=str(COMMON),Workspace='',Output=str(out),Config='',Revision=record['revision'],Backend=ROLE)
    if ROLE=='prepare':
        assert cache.name=='prepare-01' and not COMMON.exists();COMMON.mkdir(mode=0o700)
        entry='TestStreamingFullPrepare'
    else:
        # Dependents run only after successful preparation,and bind the exact
        # producing receipt/revision and all manifest bytes before using inputs.
        producer=HERE/'runs/prepare-01/results.json'
        prepared=json.loads(producer.read_text())
        assert prepared['status']=='passed' and prepared['revision']==record['revision']
        for name,seal in prepared['input_manifests_sha256'].items():
            assert hashlib.sha256((COMMON/name).read_bytes()).hexdigest()==seal
        assert shutil.disk_usage(Path(env['TMPDIR'])).free>=600<<30,'node-local SSD admission needs600GiB free'
        record['model_inputs_sha256']=COPY(record['revision'],source)
        for name in (PROFILE,PUBLICATION):
            data=subprocess.check_output(['git','show',record['revision']+':'+name],cwd=ROOT)
            target=source/name;target.parent.mkdir(parents=True,exist_ok=True);target.write_bytes(data)
            record['model_inputs_sha256'][name]=hashlib.sha256(data).hexdigest()
        publication=json.loads((source/PUBLICATION).read_text())
        assert publication['identity_verified'] and publication['header']['N']==1<<36
        assert next(x for x in publication['files'] if x['name']=='s18-code.bin')['sha256']==SHA
        profile=source/PROFILE
        configs=out/'configs'
        command=['python3','-B','experiments/streaming-local-config/build.py','--revision',record['revision'],
            '--s','18','--ram-gib','16','--disk-gib','384','--backend',ROLE,
            '--cpu-workers',str(budget['cpus']),'--worker-policy','fixed',
            '--cache-policy','off','--storage-state','advised-eviction',
            '--hardware-profile',profile,'--reference-profile',profile,'--output',configs]
        if ROLE=='cuda':command+=['--cuda-path',library]
        run('config-export',command,source,30)
        generated=json.loads((configs/'manifest.json').read_text())
        assert len(generated['configurations'])==1
        config_path=configs/generated['configurations'][0]['path']
        config=json.loads(config_path.read_text())
        # Exact client payload cap,not an RSS promise. Budgeted OS/runtime/Go
        # headroom is separate;all numerical/layout choices keep their model keys.
        for option in config['Variants']+[c['Options'] for c in config['Model']['Cases']]:option['HostBufferLimit']=2<<30
        config_path.write_text(json.dumps(config,indent=2)+'\n')
        env.update(PIR_FULL_STREAM_CONFIG=str(config_path),PIR_FULL_STREAM_PREVIEW=str(out/'preview.json'))
        run('full-config-preview',[binary,'-test.run=^TestStreamingFullConfiguration$','-test.v','-test.timeout=20s'],source,30)
        upload=cache/'upload';upload.mkdir(mode=0o700)
        spec.update(Workspace=str(Path(env['TMPDIR'])/'workspace'),Output=str(upload),Config=str(config_path))
        entry='TestStreamingFullRun'
    spec_path=out/'spec.json';spec_path.write_text(json.dumps(spec,indent=2)+'\n')
    env['PIR_FULL_STREAM_SPEC']=str(spec_path)
    try:
        run('prepare' if ROLE=='prepare' else 'encoding',[binary,'-test.run=^'+entry+'$','-test.v',
            '-test.timeout='+str(budget['worker_seconds'])+'s','-test.cpuprofile='+str(out/'cpu.pprof')],source,budget['worker_seconds']+60)
    finally:metadata(cache,out)
    if ROLE=='prepare':
        record['input_manifests_sha256']={name:hashlib.sha256((COMMON/name).read_bytes()).hexdigest() for name in ('ready.json','code-ranges.json','message-ranges.json')}
        record['shared_input']=str(COMMON/'message-packed.bin')
    else:
        encoding=json.loads((out/'encoding.json').read_text())
        assert encoding['error']=='<nil>' and encoding['result']['Encoding']['Result']['Committed']
        assert (out/'readback.json').exists()
        record['packed_output']=str(cache/'upload/packed.bin')
        record['private_work']=spec['Workspace']
        record['config_sha256']=hashlib.sha256(Path(spec['Config']).read_bytes()).hexdigest()
    run('profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'cpu.pprof'],source,90)
    record['binary_sha256']=hashlib.sha256(binary.read_bytes()).hexdigest()
    record['scope']='Full s18 mathematical encoding with verified4MiB NFS range inputs and sequential NFS packed output,local SSD private work,explicit CPU16 or oneH200/4host,byte/reuse/native codec/layout/clmul/union. Preparation is delegated and separate;no whole client source/output copy,HTTP/provider/network emulation,unfinished-transform resume,permutation or masking. Complete output readback is separate from encoder timing;cross-backend agreement waits for both terminal jobs.'


if __name__=='__main__':
    p=argparse.ArgumentParser(add_help=False);p.add_argument('--role',required=True,choices=('prepare','cpu','cuda'))
    a,remaining=p.parse_known_args();configure(a.role);sys.argv=[sys.argv[0]]+remaining
    BASE['main'](workload)
