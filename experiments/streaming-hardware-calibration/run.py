#!/usr/bin/env python3
"""One bounded paired profile and metadata replay,not a full encoding benchmark."""
import hashlib
import json
from pathlib import Path
import runpy
import shutil
import subprocess

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
BASE=runpy.run_path(str(ROOT/'experiments/streaming-batch-cpu/run.py'))
BASE['main'].__globals__.update(HERE=HERE,BUDGET=dict(BASE['BUDGET'],GPUs=1,owned_device_MiB=512))


def verify(profile):
    p=profile.data
    assert p['Complete'] and p['CPUArithmetic']=='clmul'
    assert p['Vectors']==16 and p['IOBytes']==16<<20 and p['Repeats']==3
    assert p['GPUHostWorkers']==4
    assert p['HostBudgetBytes']==256<<20 and p['DeviceBudgetBytes']==512<<20
    assert not p.get('Skipped')
    assert len(p['Points'])==43
    for s in (17,18):
        assert profile.workers(s)==[1,4,16] and profile.workers(s,'cuda')==[4]
        for kind in ('rows','columns','taylor','pointwise'):
            seals={x['Digest'] for x in p['Points'] if x['S']==s and x['Kind']==kind}
            assert len(seals)==1
        for point in p['Points']:
            assert point.get('OwnedDeviceBytes',0)<=512<<20


def copy_model_inputs(revision,source):
    """Copy only the reviewed small evidence list from the pinned Git object tree.

    Source snapshots intentionally omit historical datasets. Seal the exact small
    JSON cost inputs separately;never copy mutable HEAD data or large payloads.
    """
    def blob(name):return subprocess.check_output(['git','show',revision+':'+name],cwd=ROOT)
    names=json.loads(blob('experiments/streaming-hardware-calibration/model-inputs.json'))
    if not names or len(names)>64 or len(set(names))!=len(names):raise ValueError('bounded unique model input list required')
    total=0;seals={}
    for name in names:
        path=Path(name)
        if path.is_absolute() or '..' in path.parts or path.suffix!='.json' or path.parts[0]!='experiments':
            raise ValueError('model input escapes experiment JSON namespace')
        data=blob(name);total+=len(data)
        if total>16<<20:raise ValueError('model inputs exceed16MiB cap')
        destination=source/path;destination.parent.mkdir(parents=True,exist_ok=True)
        with destination.open('xb') as f:f.write(data)
        seals[name]=hashlib.sha256(data).hexdigest()
    return seals


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('nvcc')
    env.update(GOMAXPROCS='4',LIFTRS_CPU_PROGRESS='1',LIFTRS_GPU_TAYLOR_PROGRESS='bounded',
               CGO_CXXFLAGS='-O2 -g -DLIFTRS_FIELD_SHORTCUTS=0 -DLIFTRS_PRODUCT_BITS=4 -DLIFTRS_FIELD_CLMUL=0')
    library,binary=cache/'libliftrs-cuda.so',cache/'pir-calibrate'
    for tool in ('gcc','g++','nvcc','python3'):assert shutil.which(tool),tool
    record['model_inputs_sha256']=copy_model_inputs(record['revision'],source)
    run('cpu-hardware',['lscpu'],source,15)
    run('gpu-hardware',['nvidia-smi','--query-gpu=name,driver_version,memory.total','--format=csv'],source,15)
    local=Path(env['TMPDIR'])/'calibration-work';local.mkdir()
    run('filesystem',['df','-T',cache,local],source,15)
    run('cuda-build',['nvcc','-std=c++17','-O3','-lineinfo','-arch=sm_90','-shared','-Xcompiler=-fPIC,-pthread','encoding/liftrs-cuda/matrix.cu','encoding/liftrs-cuda/preparation.cu','-o',library],source,180)
    run('build',[go,'build','-tags','liftrs_cpp,liftrs_cuda','-ldflags=-X main.sourceRevision='+record['revision'],'-o',binary,'./cmd/pir-calibrate'],source,420)
    run('calibration',[binary,'-label','HPC Xeon / H200;local workspace and NFS residual','-cpu-workers','16','-workers','1,4,16','-cuda-library',library,'-work-dir',local,'-residual-work-dir',cache,'-output',out/'profile.json','-cpuprofile',out/'cpu.pprof','-max-seconds','300'],source,600)
    hw=runpy.run_path(str(source/'experiments/streaming-local-config/hardware_profile.py'))
    profile=hw['Profile'](out/'profile.json');verify(profile)
    assert profile.data['Revision']==record['revision']
    record['profile_sha256']=profile.digest
    record['library']=dict(path=str(library),sha256=hashlib.sha256(library.read_bytes()).hexdigest())
    run('model-checks',['python3','-B','experiments/streaming-local-config/test_hardware.py'],source,30)
    run('config-export',['python3','-B','experiments/streaming-local-config/build.py','--revision',record['revision'],'--s','18','--ram-gib','32','--disk-gib','384','--backend','both','--cpu-workers','16','--hardware-profile',out/'profile.json','--reference-profile',out/'profile.json','--cuda-path',library,'--storage-state','warm','--output',out/'configs'],source,30)
    env.update(CGO_ENABLED='0',PIR_LOCAL_CONFIG_TEST_DIR=str(out/'configs'),PIR_LOCAL_CONFIG_SELECTION_OUT=str(out/'selection.json'))
    run('ordinary-selection',[go,'test','./encoding/liftrs-shared','./cmd/pir-calibrate','-run','^TestStreaming(Hardware.*|LocalConfig)$','-count=1','-timeout=20s'],source,180)
    run('profile',[go,'tool','pprof','-top','-nodecount=20',binary,out/'cpu.pprof'],source,45)
    record['scope']='Short true-width CPU1/4/16 and one-H200 callbacks,copy and16MiB workspace/NFS I/O;full inverse/cross-backend hashes and scalar product spots. Profile-aware s18 RAM32GiB config/ordinary selection replay,not complete database,consumer validation or universal-fastest proof. New cheap I/O fixtures removed;binary/plugin/CPU profile retained.'


if __name__=='__main__':BASE['main'](workload)
