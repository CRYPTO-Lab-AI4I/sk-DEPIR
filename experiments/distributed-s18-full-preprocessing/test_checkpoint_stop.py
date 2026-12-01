#!/usr/bin/env python3
"""Validate the stop gate against real retained small commits;never cancel jobs."""
import json
from pathlib import Path
import runpy
import shutil
import tempfile

HERE=Path(__file__).resolve().parent
M=runpy.run_path(str(HERE/'stop_at_checkpoint.py'))
original=HERE.parents[1]/'.cache/liftrs/distributed-s18-full-preprocessing/full-01/s8'
expected=(8,16,65536,7381)
with tempfile.TemporaryDirectory() as temporary:
    directory=Path(temporary)
    assert M['checkpoint'](directory,'root',expected) is None
    assert M['next_stage'](directory,expected)=='root'
    for name in ['s8-checkpoint-source.json','s8-support.bin','s8-root-commit.json']+[f's8-rank-{r}-root.bin' for r in range(16)]:
        shutil.copyfile(original/name,directory/name)
    bound,checksum=M['source_binding'](directory,expected)
    assert bound['header']['K']==7381 and len(checksum)==64
    good=M['checkpoint'](directory,'root',expected)
    assert M['next_stage'](directory,expected)=='newton-2'
    assert good['known_prefix']==1 and len(good['source_sha256'])==64
    for name in ['s8-newton-2-commit.json']+[f's8-rank-{r}-newton-2.bin' for r in range(16)]:
        shutil.copyfile(original/name,directory/name)
    assert M['next_stage'](directory,expected)=='newton-4'
    path=directory/'s8-root-commit.json';saved=path.read_bytes()
    for key,value in [('source_sha256','0'*64),('ranks',8),('prefix',1),('stage','newton-8')]:
        bad=json.loads(saved);bad[key]=value;path.write_text(json.dumps(bad))
        try: M['checkpoint'](directory,'root',expected)
        except ValueError:pass
        else: raise AssertionError('invalid binding accepted:'+key)
    path.write_bytes(saved)
    shard=directory/'s8-rank-0-root.bin';payload=shard.read_bytes();shard.write_bytes(payload[:-4])
    try: M['checkpoint'](directory,'root',expected)
    except ValueError:pass
    else:raise AssertionError('incomplete shard accepted')
    shard.write_bytes(payload)
    support=directory/'s8-support.bin';support.unlink();support.symlink_to(original/'s8-support.bin')
    try: M['checkpoint'](directory,'root',expected)
    except ValueError:pass
    else:raise AssertionError('symlink support accepted')
print(json.dumps(dict(status='passed',valid_native_checkpoint=True,rejected_bindings=4,incomplete_shard=True,symlink_support=True,no_scheduler_calls=True)))
