#!/usr/bin/env python3
"""Job-side one-shot stop after an agreed durable checkpoint, not agent polling."""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import resource
import subprocess
import time


def bounded_json(path):
    if path.is_symlink() or not path.is_file() or path.stat().st_size>65536:
        raise ValueError('invalid checkpoint metadata:'+str(path))
    data=path.read_bytes()
    return json.loads(data),hashlib.sha256(data).hexdigest()


def source_binding(directory, expected=(18,16,1<<36,16300262095)):
    """Check a completed discovery descriptor/extent;hash payload on recovery."""
    s,wanted_ranks,wanted_n,wanted_k=expected
    label=f's{s}'
    source,source_sha=bounded_json(directory/(label+'-checkpoint-source.json'))
    h=source['header']; ranks=source['Ranks']; n=h['N']; k=h['K']
    if source['version']!=1 or h['Spec']!={'FieldDegree':s,'Dimension':2,'CurveDegree':5} or ranks!=wanted_ranks or n!=wanted_n or k!=wanted_k:
        raise ValueError('unexpected source identity')
    if source['SupportFormat']!='uint64-exponents-le' or source['SupportBytes']!=8*k or len(bytes.fromhex(source['SupportSHA']))!=32:
        raise ValueError('unexpected support descriptor')
    support=directory/(label+'-support.bin')
    if support.is_symlink() or not support.is_file() or support.stat().st_size!=8*k:
        raise ValueError('support size/type mismatch')
    return source,source_sha


def checkpoint(directory, stage, expected=(18,16,1<<36,16300262095)):
    """Validate committed metadata/extents;the native resumer hashes payloads."""
    s,wanted_ranks,wanted_n,wanted_k=expected
    label=f's{s}'
    marker=directory/f'{label}-{stage}-commit.json'
    if not marker.exists(): return None
    source,source_sha=source_binding(directory,expected)
    record,record_sha=bounded_json(marker)
    h=source['header'];ranks=source['Ranks'];n=h['N'];k=h['K']
    prefix=k+1 if stage=='root' else int(stage.removeprefix('newton-'))
    for key,value in dict(layout='prefix',s=s,k=k,n=n,prefix=prefix,ranks=ranks,stage=stage,source_sha256=source_sha,support_sha256=source['SupportSHA']).items():
        if record.get(key)!=value: raise ValueError('checkpoint binding:'+key)
    if len(record['sha256'])!=ranks: raise ValueError('checkpoint shard count')
    for rank,digest in enumerate(record['sha256']):
        if len(bytes.fromhex(digest))!=32: raise ValueError('invalid shard digest')
        path=directory/f'{label}-rank-{rank}-{stage}.bin'
        size=4*min(n//ranks,max(0,prefix-rank*(n//ranks)))
        if path.is_symlink() or not path.is_file() or path.stat().st_size!=size:
            raise ValueError('checkpoint shard extent:'+str(rank))
    return dict(resume_directory=str(directory),source_sha256=source_sha,known_prefix=1 if stage=='root' else prefix,
                checkpoint_file=str(marker),checkpoint_sha256=record_sha)


def next_stage(directory, expected=(18,16,1<<36,16300262095)):
    """Select a future boundary so work already underway is not discarded."""
    s,ranks,n,k=expected;label=f's{s}'
    if (directory/(label+'-publication.json')).is_file(): return None
    if checkpoint(directory,'root',expected) is None: return 'root'
    known=1
    for path in directory.glob(label+'-newton-*-commit.json'):
        stage=path.name[len(label)+1:-len('-commit.json')]
        if checkpoint(directory,stage,expected) is None: continue
        known=max(known,int(stage.removeprefix('newton-')))
    target=n-k
    return None if known>=target else 'newton-'+str(min(2*known,target))


def main():
    p=argparse.ArgumentParser(description=__doc__)
    p.add_argument('--job-id',required=True)
    p.add_argument('--directory',required=True,type=Path)
    p.add_argument('--receipt',required=True,type=Path)
    p.add_argument('--stage',default='next',help='next future commit,root,or newton-<prefix>')
    p.add_argument('--check',action='store_true')
    args=p.parse_args()
    if not args.job_id.isdigit() or (args.stage not in ('root','next') and not(args.stage.startswith('newton-') and args.stage[7:].isdigit())):
        raise ValueError('invalid job/stage')
    if args.stage=='next': args.stage=next_stage(args.directory)
    if args.stage is None:
        print(json.dumps(dict(event='no-more-compute-checkpoints',action='leave original job running to publication')),flush=True)
        return
    if args.check:
        print(json.dumps(dict(status='one-shot checkpoint control configured;no scheduler call',stage=args.stage,checkpoint=checkpoint(args.directory,args.stage))))
        return
    if os.environ.get('SLURM_JOB_ID')!=args.job_id:
        raise RuntimeError('control must run within the original allocation')
    metadata_path=args.receipt.parent/'results.json'
    if metadata_path.stat().st_size>4<<20: raise ValueError('oversized run identity')
    owner=json.loads(metadata_path.read_text())
    if owner.get('job_id')!=args.job_id or Path(owner['cache']).resolve()/'s18'!=args.directory.resolve():
        raise ValueError('checkpoint directory does not belong to this allocation')
    resource.setrlimit(resource.RLIMIT_AS,(128<<20,128<<20))
    began=time.monotonic()
    armed=dict(event='armed',job_id=args.job_id,step_id=os.environ.get('SLURM_STEP_ID'),stage=args.stage)
    args.receipt.parent.mkdir(parents=True,exist_ok=True)
    args.receipt.with_name('checkpoint-stop-armed.json').write_text(json.dumps(armed,indent=2)+'\n')
    print(json.dumps(armed),flush=True)
    while True:
        selected=checkpoint(args.directory,args.stage)
        if selected is not None:
            # The producer has fsynced payloads before publishing the marker.
            # Sync this directory too in case observation races its final fsync.
            source_dir=os.open(args.directory,os.O_RDONLY|os.O_DIRECTORY)
            try: os.fsync(source_dir)
            finally: os.close(source_dir)
            action=dict(event='intentional-checkpoint-stop',job_id=args.job_id,stage=args.stage,
                        utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),recovery=selected,
                        checks='Committed metadata/source bindings and all shard/support extents;resumer verifies full checksums before GPU')
            args.receipt.parent.mkdir(parents=True,exist_ok=True)
            # Persist the reason and exact restart binding before stopping the job.
            with args.receipt.open('x') as stream:
                json.dump(action,stream,indent=2);stream.write('\n');stream.flush();os.fsync(stream.fileno())
            descriptor=os.open(args.receipt.parent,os.O_RDONLY|os.O_DIRECTORY)
            try: os.fsync(descriptor)
            finally: os.close(descriptor)
            print(json.dumps(action),flush=True)
            subprocess.run(['scancel',args.job_id],check=True,timeout=30)
            return
        if time.monotonic()-began>94*3600: raise TimeoutError('no checkpoint before parent worker deadline')
        print(json.dumps(dict(event='waiting-checkpoint',stage=args.stage,elapsed_seconds=time.monotonic()-began,
                             scope='observation only;no numerical progress claimed')),flush=True)
        time.sleep(30)


if __name__=='__main__': main()
