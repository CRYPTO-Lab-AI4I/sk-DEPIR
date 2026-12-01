#!/usr/bin/env python3
"""No-GPU configuration and launcher checks before requesting the allocation."""
from pathlib import Path
import copy
import json
import runpy
import subprocess
import tempfile
import sys
import os
from unittest.mock import patch

HERE=Path(__file__).resolve().parent
M=runpy.run_path(str(HERE/'run.py'))
b=json.loads((HERE/'budget.json').read_text()); M['validate'](b)
for field,value in [('rss_GiB_per_rank',300),('host_request_GiB_per_node',800),
                    ('host_reserve_GiB_per_rank',300),('owned_gpu_GiB_per_rank',96),
                    ('controller_hours',101),('retained_GiB',2048)]:
    bad=copy.deepcopy(b);bad[field]=value
    try: M['validate'](bad)
    except AssertionError: pass
    else: raise AssertionError('accepted unsafe '+field)
# Scalar policy is also read by the existing actual MPI command, which --check
# validates without MPI/CUDA initialization. No independent GPU rebuild needed.
binary=HERE.parents[1]/'.cache/liftrs/distributed-discovery-restart/recovery-01/pir-preprocess-mpi'
with tempfile.TemporaryDirectory() as directory:
    directory=Path(directory)
    for s in (8,18):
        config=M['config'](s,directory/'output',directory/'library.so',b)
        path=directory/'config.json'; path.write_text(json.dumps(config))
        result=subprocess.run([str(binary),'--config',str(path),'--check-config'],capture_output=True,text=True,check=True,timeout=5)
        assert json.loads(result.stdout)==config
    # The command's coefficient count is roots+1, so the largest allowed list
    # must leave that final coefficient within the admitted full shard.
    assert config['max_root_words']+1==config['max_local_words']==1<<32
script=(HERE/'run.sbatch').read_text()
assert all(text in script for text in ['--nodes=8','--ntasks-per-node=2','--cpus-per-task=4','--mem=864G','--gres=gpu:h200:2','--time=4-04:00:00','--no-requeue','--exclude=gnode03,gnode10'])
# Exercise a denied fixture independently of the live job's admission state.
# main rejects it before checking Slurm or creating output directories.
with tempfile.TemporaryDirectory() as directory:
    directory=Path(directory); denied=copy.deepcopy(b); denied['admitted']=False
    (directory/'budget.json').write_text(json.dumps(denied))
    with patch.dict(M['main'].__globals__,HERE=directory), patch.object(sys,'argv',['run.py','not-admitted']):
        try: M['main']()
        except RuntimeError as error: assert 'resource agreement has not been recorded' in str(error)
        else: raise AssertionError('unadmitted fixture was allowed')
    assert list(directory.iterdir())==[directory/'budget.json']

# A node-local controller cwd must never leak to remote srun tasks, for either
# numerical ranks or node preflight. This constructs commands only, no Slurm.
previous=Path.cwd()
with tempfile.TemporaryDirectory() as local_source:
    try:
        os.chdir(local_source)
        for arguments in [('--mpi=pmix_v3','--ntasks=16'),('--ntasks=8','bash','node.sh')]:
            command=M['srun_command'](*arguments)
            assert command[:2]==['srun','--chdir='+str(HERE.parents[1])]
            assert command[2:]==list(arguments)
    finally: os.chdir(previous)

# A resume config selects the existing shared recovery code with no resource
# increase. Verify all three durable entry points with the actual CLI reader.
with tempfile.TemporaryDirectory() as directory:
    directory=Path(directory)
    for known in (0,1,8):
        recovery=dict(resume_directory=str(directory/'old'),source_sha256='ab'*32,known_prefix=known)
        c=M['config'](18,directory/'new',directory/'library.so',b,recovery)
        path=directory/'resume.json';path.write_text(json.dumps(c))
        result=subprocess.run([str(binary),'--config',str(path),'--check-config'],capture_output=True,text=True,check=True,timeout=5)
        decoded=json.loads(result.stdout)
        assert decoded.get('known_prefix',0)==known
        if known==0: c.pop('known_prefix') # Go omits the zero-valued checkpoint prefix.
        assert decoded==c
short=M['time_budget'](b,80)
assert (short['worker_hours'],short['controller_hours'],short['scheduler_hours'])==(74,79,80)
assert all(short[key]==value for key,value in b.items() if not key.endswith('_hours'))
for hours in (6,101):
    try: M['time_budget'](b,hours)
    except ValueError: pass
    else: raise AssertionError('unsafe rollover time accepted')
# Automatic scheduler requeue must not reuse/overwrite the prior run namespace.
with patch.dict(os.environ,SLURM_RESTART_COUNT='1'), patch.object(sys,'argv',['run.py','requeue-denied']):
    try: M['main']()
    except RuntimeError as error: assert 'automatic requeue refused' in str(error)
    else: raise AssertionError('automatic cold replay accepted')
print(json.dumps(dict(status='passed',unsafe_budgets_rejected=6,actual_command_configs=[8,18],admission_block=True,shared_step_cwd=True,recovery_configs=[0,1,8],shorter_time_budget=True)))
