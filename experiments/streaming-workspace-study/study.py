#!/usr/bin/env python3
"""Storage-only proofs and capacity projections; no FFT/PIR arithmetic benchmark."""
import argparse
import cProfile
from collections import deque
import hashlib
import json
from pathlib import Path
import random
import struct
import platform
import subprocess
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

def sha(path):
    with path.open('rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()

class Words:
    def __init__(self,path,width,values):
        self.path=path;self.width=width;self.code='I'if width==4 else 'Q'
        self.file=path.open('w+b');self.read_bytes=0;self.write_bytes=0
        self.write(0,values);self.read_bytes=self.write_bytes=0
    def read(self,first,count):
        self.file.seek(first*self.width);raw=self.file.read(count*self.width)
        assert len(raw)==count*self.width
        self.read_bytes+=len(raw)
        return list(struct.unpack('<'+str(count)+self.code,raw))
    def write(self,first,values):
        raw=struct.pack('<'+str(len(values))+self.code,*values)
        self.file.seek(first*self.width);assert self.file.write(raw)==len(raw)
        self.file.flush();self.write_bytes+=len(raw)
    def truncate(self,count):self.file.truncate(count*self.width);self.file.flush()
    def close(self):self.file.close()

def square(store,offset,size,edge):
    assert size%edge==0
    def read(r,c):return [v for k in range(edge)for v in store.read(offset+(r+k)*size+c,edge)]
    def put(r,c,values):
        for k in range(edge):store.write(offset+(r+k)*size+c,values[k*edge:(k+1)*edge])
    def local(values):
        for r in range(edge):
            for c in range(r+1,edge):
                a,b=r*edge+c,c*edge+r;values[a],values[b]=values[b],values[a]
    for r in range(0,size,edge):
        for c in range(r,size,edge):
            a=read(r,c)
            if r==c:local(a);put(r,c,a)
            else:
                b=read(c,r);local(a);local(b)
                put(c,r,a);put(r,c,b)

def shuffle_rows(store,offset,columns,inverse):
    # Only2*columns row flags, not one flag per matrix element.
    rows=2*columns;seen=bytearray(rows)
    for leader in range(rows):
        if seen[leader]:continue
        current=leader;carry=store.read(offset+current*columns,columns)
        while True:
            target=(current%2)*columns+current//2 if inverse else (current%columns)*2+current//columns
            following=None if target==leader else store.read(offset+target*columns,columns)
            store.write(offset+target*columns,carry);seen[current]=1
            if target==leader:break
            current=target;carry=following
    assert all(seen)

def rectangular(store,offset,columns,edge,inverse=False):
    if inverse:shuffle_rows(store,offset,columns,True)
    square(store,offset,columns,edge);square(store,offset+columns*columns,columns,edge)
    if not inverse:shuffle_rows(store,offset,columns,False)

def transpose_proofs(directory):
    rows=[]
    for width in (4,8):
        for columns in (4,16,32):
            for rectangular_shape in (False,True):
                height=2*columns if rectangular_shape else columns;n=height*columns
                mask=(1<<(8*width))-1
                source=[(j*0x9e3779b97f4a7c15+73)&mask for j in range(n)]
                guards=[mask]*7;path=directory/f'transpose-w{width}-r{height}-c{columns}.bin'
                store=Words(path,width,guards+source+guards);offset=len(guards);edge=min(4,columns)
                if rectangular_shape:rectangular(store,offset,columns,edge)
                else:square(store,offset,columns,edge)
                forward=(store.read_bytes,store.write_bytes)
                assert store.read(offset,n)==[source[r*columns+c]for c in range(columns)for r in range(height)]
                if rectangular_shape:rectangular(store,offset,columns,edge,True)
                else:square(store,offset,columns,edge)
                assert store.read(0,n+2*len(guards))==guards+source+guards
                passes=2 if rectangular_shape else 1
                assert forward==(passes*n*width,passes*n*width)
                store.close()
                rows.append(dict(width=width,rows=height,columns=columns,forward_read_bytes=forward[0],forward_write_bytes=forward[1],coordinate_and_inverse_checks=True,sibling_guards_preserved=True,tile_payload_bytes=2*edge*edge*width,row_cycle_payload_bytes=2*columns*width+2*columns if rectangular_shape else 0,result_sha256=sha(path)))
    return rows

def packed(values,bits):
    # Independent bit-address oracle used only by the tiny test harness.
    out=bytearray((len(values)*bits+7)//8)
    for j,value in enumerate(values):
        assert 0<=value<1<<bits
        for k in range(bits):out[(j*bits+k)//8]|=((value>>k)&1)<<((j*bits+k)%8)
    return bytes(out)

class BucketLog:
    """Append-only chunks; freeing relocates at most one live tail chunk."""
    def __init__(self,path,n,s,b,records,compact,observe):
        self.file=path.open('w+b');self.n=n;self.s=s;self.b=b;self.compact=compact
        self.low=2*s-b;self.width=(3*s-b+7)//8 if compact else 8
        self.records=records;self.slot_bytes=records*self.width;self.observe=observe
        self.buffers=[bytearray()for _ in range(1<<b)];self.hashes=[hashlib.sha256()for _ in self.buffers]
        self.counts=[0]*len(self.buffers);self.queues=[deque()for _ in self.buffers];self.slots=[]
        self.relocation_bytes=0;self.chunks=0
    def add(self,key,value):
        assert 0<=key<self.n and 0<=value<1<<self.s
        bucket=key>>self.low;self.counts[bucket]+=1
        assert self.counts[bucket]<=self.n//len(self.buffers)
        full=(key<<self.s)|value
        item=(((key&((1<<self.low)-1))<<self.s)|value)if self.compact else full
        self.hashes[bucket].update(struct.pack('<Q',full))
        self.buffers[bucket].extend(item.to_bytes(self.width,'little'))
        if len(self.buffers[bucket])==self.slot_bytes:self.flush(bucket)
    def flush(self,bucket):
        payload=self.buffers[bucket]
        if not payload:return
        node=dict(slot=len(self.slots),bucket=bucket,count=len(payload)//self.width,digest=self.hashes[bucket].digest())
        self.file.seek(node['slot']*self.slot_bytes)
        self.file.write(payload+bytes(self.slot_bytes-len(payload)));self.file.flush()
        self.slots.append(node);self.queues[bucket].append(node);self.chunks+=1;self.observe()
        self.buffers[bucket]=bytearray();self.hashes[bucket]=hashlib.sha256()
    def finish(self):
        assert all(c==self.n//len(self.buffers)for c in self.counts)
        for b in range(len(self.buffers)):self.flush(b)
    def release(self,node):
        slot=node['slot'];last=len(self.slots)-1;assert self.slots[slot]is node
        if slot!=last:
            self.file.seek(last*self.slot_bytes);raw=self.file.read(self.slot_bytes)
            assert len(raw)==self.slot_bytes
            self.file.seek(slot*self.slot_bytes);self.file.write(raw)
            moved=self.slots[last];moved['slot']=slot;self.slots[slot]=moved
            self.relocation_bytes+=2*self.slot_bytes
        self.slots.pop();self.file.truncate(len(self.slots)*self.slot_bytes);self.file.flush();self.observe()
    def take(self,bucket):
        values=[None]*(self.n//len(self.buffers))
        while self.queues[bucket]:
            node=self.queues[bucket].popleft();assert node['bucket']==bucket
            self.file.seek(node['slot']*self.slot_bytes);raw=self.file.read(node['count']*self.width)
            assert len(raw)==node['count']*self.width
            digest=hashlib.sha256()
            for first in range(0,len(raw),self.width):
                item=int.from_bytes(raw[first:first+self.width],'little')
                if self.compact:assert item<1<<(3*self.s-self.b)
                key=((bucket<<self.low)|(item>>self.s))if self.compact else item>>self.s
                value=item&((1<<self.s)-1)
                assert key<self.n and key>>self.low==bucket
                digest.update(struct.pack('<Q',(key<<self.s)|value))
                index=key&((1<<self.low)-1);assert values[index]is None
                values[index]=value
            # Includes omitted prefix: detect a mislabeled bucket as well as payload changes.
            assert digest.digest()==node['digest']
            self.release(node)
        assert all(v is not None for v in values)
        return values


def canonical_proof(directory,s,width,compact):
    n=1<<(2*s);b=min(4,s);records=16
    rng=random.Random(28000+s);keys=list(range(1,n));rng.shuffle(keys)
    values=[rng.randrange(1<<s)for _ in keys];parity=0
    for v in values:parity^=v
    expected=[None]*n;expected[0]=parity
    for key,value in zip(keys,values):expected[key]=value
    label=f'canonical-s{s}-w{width}-'+('suffix'if compact else 'full')
    a,bpath,outpath=[directory/(label+suffix)for suffix in ('.coeff','.buckets','.packed')]
    source=Words(a,width,values+[0]);bpath.touch();outpath.touch();peak=0
    def observe():
        nonlocal peak
        peak=max(peak,sum(p.stat().st_size for p in (a,bpath,outpath)))
    observe();log=BucketLog(bpath,n,s,b,records,compact,observe)
    end=n-1;seen=0;check_parity=0
    while end:
        first=max(0,end-23);tile=source.read(first,end-first)
        # Data now live in bounded RAM; delete only this consumed private suffix.
        source.truncate(first);observe()
        for j,value in enumerate(tile):log.add(keys[first+j],value);check_parity^=value;seen+=1
        end=first
    assert seen==n-1 and check_parity==parity and source.read_bytes==(n-1)*width
    log.add(0,parity);log.finish()
    with outpath.open('wb')as out:
        acc=used=0
        for bucket in range(1<<b):
            for value in log.take(bucket):
                acc|=value<<used;used+=s
                while used>=8:out.write(bytes([acc&255]));acc>>=8;used-=8
            out.flush();observe()
        assert used==0
    source.close();log.file.close();observe()
    assert outpath.read_bytes()==packed(expected,s)
    assert a.stat().st_size==bpath.stat().st_size==0
    slots=(n+records-1)//records
    # Chosen tiny cases have uniform buckets and exact chunk sizes. No sparse holes.
    assert n//(1<<b)%records==0
    assert peak<=max(n*width,slots*log.slot_bytes)
    assert log.relocation_bytes<=2*n*log.width
    return dict(s=s,width=width,bucket_bits=b,compact=compact,peak_workspace_and_local_output_bytes=peak,native_single_fft_bytes=n*width,full_record_bytes=n*8,record_bytes=log.width,coefficient_values_read_once=seen,parity_checks=True,per_bucket_exact_coverage=True,original_full_tag_chunk_hashes=True,chunk_relocation_bytes=log.relocation_bytes,chunk_index_entries=log.chunks,output_bytes=outpath.stat().st_size,output_sha256=sha(outpath),scope='Symbolic permutation supplied by harness, not a PIR/FFT run. Index memory is extra; source is consumed only after tile is in RAM.')

def corruption_checks(directory):
    messages=[]
    for kind in ('payload','bucket','prefix-relabel','padding'):
        s=6 if kind=='padding'else 4;n=1<<(2*s)
        path=directory/('reject-'+kind+'.bin');log=BucketLog(path,n,s,4,16,True,lambda:None)
        for key in range(n):log.add(key,key%(1<<s))
        log.finish();bucket=15 if kind=='padding'else 0;node=log.queues[bucket][0]
        if kind=='bucket':node['bucket']=1
        elif kind=='prefix-relabel':
            log.queues[0].popleft();node['bucket']=1;log.queues[1].appendleft(node);bucket=1
        else:
            offset=node['slot']*log.slot_bytes+(log.width-1 if kind=='padding'else 0)
            log.file.seek(offset);raw=log.file.read(1)
            log.file.seek(offset);log.file.write(bytes([raw[0]^(128 if kind=='padding'else 1)]));log.file.flush()
        try:log.take(bucket)
        except AssertionError:messages.append(kind+' rejected')
        else:raise AssertionError('corruption admitted')
        log.file.close()
    return messages


def packing_checks():
    rows=[]
    for bits in (32,34,36):
        values=[0,(1<<bits)-1,1<<(bits-1)]+[random.Random(j+bits).getrandbits(bits)for j in range(255)]
        raw=packed(values,bits);acc=used=0;decoded=[]
        for byte in raw:
            acc|=byte<<used;used+=8
            while used>=bits and len(decoded)<len(values):
                decoded.append(acc&((1<<bits)-1));acc>>=bits;used-=bits
        assert decoded==values and len(raw)==(len(values)*bits+7)//8
        byte_width=(bits+7)//8
        assert [int.from_bytes(v.to_bytes(byte_width,'little'),'little')for v in values]==values
        try:packed([1<<bits],bits)
        except AssertionError:pass
        else:raise AssertionError('high bits silently discarded')
        rows.append(dict(field_bits=bits,values=len(values),dense_bytes=len(raw),byte_aligned_bytes=byte_width*len(values),roundtrip_and_range_checks=True))
    return rows


def model():
    baseline=json.loads((ROOT/'experiments/streaming-client-plan/estimates.json').read_text())['rows'];rows=[]
    for r in baseline:
        s=r['s'];n=r['n'];k=r['k'];l=1<<(2*k-2).bit_length();assert 2*l<=n
        w=4 if s<=16 else 8;bucket_bits=12
        modes=dict(current=16*n,packing_only_byte=2*n*((3*s+7)//8),packing_only_bits=2*n*3*s//8,inplace_fft_only=16*n,inplace_and_consuming_buckets=8*n,plus_byte_fields_and_suffix=max(n*((2*s+7)//8),n*((3*s-bucket_bits+7)//8)),plus_bit_fields_and_suffix=max(n*2*s//8,n*(3*s-bucket_bits)//8))
        rows.append(dict(s=s,n=n,prefix_elements=l,native_extension_bytes=w,bucket_bits=bucket_bits,working_GiB={key:value/(1<<30)for key,value in modes.items()},full_cache_local_reserve_GiB={key:1.2*(value/(1<<30)+r['packed_plaintext_GiB']+r['encoding_artifact_GiB']+r['packed_output_GiB'])for key,value in modes.items()},lifetime_local_reserve_GiB={key:1.2*(value/(1<<30)+r['packed_plaintext_GiB']+r['encoding_artifact_GiB']+(0 if key.startswith(('inplace_and','plus_'))else r['packed_output_GiB']))for key,value in modes.items()},extra_rectangular_transpose_read_write_GiB=6*n*w/(1<<30),index_RAM_MiB_byte_suffix_bound=64*(n//(1<<15))/(1<<20),bucket_queue_MiB_byte_suffix=(1<<bucket_bits)*(1<<15)*((3*s-bucket_bits+7)//8)/(1<<20),notes='All new modes are storage projections; assumes bounded compacting bucket log, no sparse holes, immediate truncation reclamation plus filesystem margin. No extra arithmetic transforms. Full cache/input/output added conservatively.'))
    return rows

def run(directory):
    directory.mkdir(parents=True,exist_ok=False)
    a=transpose_proofs(directory)
    b=[canonical_proof(directory,s,w,compact)for s in (4,5,6)for w in (4,8)for compact in (False,True)]
    corruption=corruption_checks(directory)
    artifacts={str(p.relative_to(directory)):dict(bytes=p.stat().st_size,sha256=sha(p))for p in directory.iterdir()if p.is_file()}
    assert sum(x['bytes']for x in artifacts.values())<1<<20
    return dict(status='passed_storage_only_proofs',environment=dict(kind='HPC local bounded Python storage proof',python=platform.python_version(),platform=platform.platform(),GPUs=0,Slurm_jobs=0),artifacts=artifacts,revision=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip(),source_sha256=sha(Path(__file__)),baseline_model_sha256=sha(ROOT/'experiments/streaming-client-plan/estimates.json'),transpose_cases=a,canonical_cases=b,corruption_rejections=corruption,packing_checks=packing_checks(),capacity_projections=model(),limitations='No production integration, native/GPU execution, large-size correctness, latency, RSS or filesystem-allocation guarantee. No FFT arithmetic rerun; data movement/packing/hash work is extra. Private test artifacts only; existing caches untouched.')

if __name__=='__main__':
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--check',action='store_true');p.add_argument('--out',type=Path);args=p.parse_args()
    if args.check:
        with tempfile.TemporaryDirectory()as d:result=run(Path(d)/'data')
        print(json.dumps(dict(status=result['status'],transpose_cases=len(result['transpose_cases']),canonical_cases=len(result['canonical_cases']),corruption_rejections=result['corruption_rejections'],packing_cases=len(result['packing_checks']),capacity_projections=result['capacity_projections']),indent=2))
    else:
        assert args.out is not None,'--out required; fresh output directory only'
        args.out.mkdir(parents=True,exist_ok=False)
        profile=cProfile.Profile();result=profile.runcall(run,args.out/'data')
        profile.dump_stats(args.out/'study.cprofile')
        (args.out/'results.json').write_text(json.dumps(result,indent=2)+'\n')
        print(json.dumps(dict(status=result['status'],results=str(args.out/'results.json'))))
