"""Portable,explicit component normalization of the existing HPC cost model.

Profiles are synchronous service measurements,not whole-encoding speed ratios.
Worker interpolation is linear in1/workers and only within measured endpoints.
The residual split and transfer fraction are disclosed hypotheses;network prices
and resource admission belong to the existing Go selector,not this module.
"""
import copy
import hashlib
import json
import math
from pathlib import Path

ROOT=Path(__file__).resolve().parents[2]
PHASES=ROOT/'experiments/streaming-phase-forecast/runs/phases-01/runs/native/input.json'
LAYOUT=ROOT/'experiments/streaming-vector-layout/runs/layout-01/cases.json'
KINDS=('rows','columns','taylor','pointwise')


def positive(x):
    return isinstance(x,(int,float)) and not isinstance(x,bool) and math.isfinite(x) and x>0


class Profile:
    def __init__(self,path):
        self.path=Path(path)
        self.digest=hashlib.sha256(self.path.read_bytes()).hexdigest()
        self.data=json.loads(self.path.read_text())
        d=self.data
        if (d.get('Version')!=1 or d.get('Signature')!='liftrs-hardware-v1' or
            d.get('Complete') is not True or d.get('CPUArithmetic') not in ('portable','clmul') or
            not d.get('Label') or not d.get('Revision') or d['Revision']=='unknown' or
            not positive(d.get('Vectors')) or not positive(d.get('IOBytes')) or not positive(d.get('Repeats'))):
            raise ValueError('complete,revision-bound v1 hardware profile required')
        self.points={}
        for p in d['Points']:
            key=tuple(p.get(k,default) for k,default in (('Kind',''),('Backend',''),('Location',''),('S',0),('Workers',0)))
            if key in self.points or not positive(p.get('SecondsPerUnit')) or not positive(p.get('Units')) or not positive(p.get('Workers')):
                raise ValueError('unique positive hardware points required')
            samples=p.get('Samples',[])
            if len(samples)!=d['Repeats'] or not all(positive(x) for x in samples):
                raise ValueError('complete finite repeated samples required')
            if not math.isclose(sorted(samples)[len(samples)//2],p['SecondsPerUnit'],rel_tol=1e-12):
                raise ValueError('profile median does not match samples')
            if key[0] in KINDS:
                if key[3] not in (17,18) or p['Units']!=(1<<key[3])*d['Vectors']:
                    raise ValueError('kernel profile shape/units mismatch')
                seal=p.get('Digest','')
                if len(seal)!=64 or any(c not in '0123456789abcdef' for c in seal):
                    raise ValueError('kernel profile seal required')
            self.points[key]=p

    def workers(self,s,backend='cpu'):
        return sorted(set.intersection(*[
            {k[4] for k in self.points if k[:4]==(kind,backend,'',s)} for kind in KINDS]))

    def point(self,kind,backend='host',location='',s=0,workers=1):
        exact=self.points.get((kind,backend,location,s,workers))
        if exact:return exact['SecondsPerUnit']
        rows=sorted((k[4],p['SecondsPerUnit']) for k,p in self.points.items() if k[:4]==(kind,backend,location,s))
        if backend!='cpu' or not rows or workers<rows[0][0] or workers>rows[-1][0]:
            raise ValueError(f'no measured/interpolated coverage:{kind}/{backend}/{location}/s{s}/w{workers}')
        for (lo,a),(hi,b) in zip(rows,rows[1:]):
            if lo<=workers<=hi:
                fraction=(1/workers-1/lo)/(1/hi-1/lo)
                return a+fraction*(b-a)
        raise ValueError('missing profile interval')

    def location(self,preferred):
        return preferred if any(k[2]==preferred for k in self.points) else 'workspace'


def compatible(reference,target,s,backend,workers):
    for key in ('Version','Signature','Vectors','IOBytes'):
        if reference.data[key]!=target.data[key]:
            raise ValueError('profile workload shape mismatch:'+key)
    for kind in KINDS:
        reference.point(kind,backend,s=s,workers=4)
        target.point(kind,backend,s=s,workers=workers)
        # Equal fields/batches must implement exactly the same maps.
        seals={p.get('Digest') for profile in (reference,target) for k,p in profile.points.items()
               if k[0]==kind and k[1] in ('cpu',backend) and k[3]==s}
        if len(seals)!=1 or not next(iter(seals)) or len(next(iter(seals)))!=64:
            raise ValueError('probe output seals differ or are missing')


def choices(profile,s,maximum,policy):
    measured=profile.workers(s)
    if not measured or maximum<min(measured) or maximum>max(measured):
        raise ValueError('admitted worker maximum is outside the profile;collect bounding points')
    if policy=='fixed':return [maximum]
    return sorted({w for w in measured+[1,2,4,8,16,maximum] if min(measured)<=w<=maximum})


def phase_budgets(s,backend):
    """Existing CPU native floors;GPU callback shares from matched file phases."""
    manifest=json.loads(PHASES.read_text())
    item=next(i for i in manifest['Items'] if (i['S'],i['Backend'],i['Family'])==(s,backend,'compact'))
    result={}
    layout=json.loads(LAYOUT.read_text())
    for stage in item['Layout']:
        phase=stage['Evidence']['phase'];kind=phase.lower()
        if backend=='cpu':
            result[kind]=manifest['NativePhaseShare']*max(0.,stage['EligibleSeconds']-stage['ArithmeticSavingsSeconds'])
        else:
            samples=[sample['file_phase'] for row in layout if row['s']==s and row.get('file_phase') and
                     row.get('vector_layout')=='native' and row['columns']==(phase=='Columns')
                     for sample in row['samples'] if sample['backend']=='cuda']
            if not samples:raise ValueError('matched GPU callback/phase evidence missing')
            share=sum(x['callback_seconds'] for x in samples)/sum(x['phase_seconds'] for x in samples)
            # Keep existing layout correction out of the callback floor.
            result[kind]=min(stage['PhaseSeconds'],stage['PhaseSeconds']*share)
    union=item['Union']
    taylor=(union['EligibleSeconds']-min(union['EligibleSeconds'],union['SavingsSeconds']*manifest['TaylorGainTransfer']))
    taylor*=1-(1-item['Codec']['Ratio'])*manifest['CodecGainTransfer']
    # Block kernels cover only a fraction of inclusive Taylor service.
    result['taylor']=.5*taylor
    return result


def rebase(config,row,reference,target,s,backend,workers,ram_gib,state,transfer=.5):
    """Return a separate hardware scenario;never overwrite the HPC control model.

    Ratios affect explicit components only. Half-transfer damps both gains and
    slowdowns;also export0/1 sensitivities when decisions depend on uncertainty.
    It is not a conservative runtime bound. Assumed residual mix:25% scalar
    service,25% memory copy,50% sequential storage (not measured phase shares).
    """
    if not 0<=transfer<=1 or not math.isfinite(transfer):raise ValueError('hardware transfer0..1 required')
    if not 4<=ram_gib<=1024:raise ValueError('hardware-profile RAM range4..1024GiB required')
    if reference.data['CPUArithmetic']!='clmul':raise ValueError('HPC source anchors require a clmul reference profile')
    compatible(reference,target,s,backend,workers)
    if not target.workers(s):raise ValueError('CPU host probe coverage missing')
    def ratio(kind,b='host',location='',w=1):
        ref_location=reference.location(location) if location else ''
        dst_location=target.location(location) if location else ''
        return target.point(kind,b,dst_location,s if b!='host' else 0,w)/reference.point(kind,b,ref_location,s if b!='host' else 0,4 if b!='host' else 1)
    def scaled(value):return 1+transfer*(value-1)
    kernel={k:scaled(ratio(k,backend,w=workers)) for k in KINDS}
    # CPU-side residual work exists on both backends;do not price it with GPU arithmetic.
    host_workers=min(workers,max(target.workers(s)))
    scalar=scaled(ratio('pointwise','cpu',w=host_workers))
    memory=scaled(ratio('memory-copy'))
    read_kind='disk-read-warm' if state=='warm' else 'disk-read-advised'
    stride_kind='disk-stride-warm' if state=='warm' else 'disk-stride-advised'
    stride=scaled(ratio(stride_kind,location='workspace'))
    write=scaled(ratio('disk-write-sync',location='workspace'))
    seq=scaled(ratio(read_kind,location='residual'))
    residual_ratio=.25*scalar+.25*memory+.5*seq
    budgets=phase_budgets(s,backend)
    untouched=row['unchanged_nontranspose_local_seconds']
    residual=untouched-sum(budgets.values())
    if residual<0:raise ValueError('component budgets exceed source')
    out=copy.deepcopy(config)
    total=ram_gib<<30;headroom=max(2<<30,total//5)
    host_limit=total-headroom-out['Budget']['TransportBytes']
    out['Budget']['Memory'].update(TotalBytes=total,HeadroomBytes=headroom)
    for option in out['Variants']:
        option.update(Workers=workers,CPUArithmetic=target.data['CPUArithmetic'],HostBufferLimit=host_limit)
        if backend=='cuda':
            option['DeviceMemoryLimit']=min(option['DeviceMemoryLimit'],target.data['DeviceBudgetBytes'])
    ledger=[]
    for case,old in zip(out['Model']['Cases'],row['reader_ledgers']):
        case['Options']=copy.deepcopy(next(v for v in out['Variants'] if
            not v.get('ResidentScope') and v['Full']['TransposeReaders']==old['readers']))
        # Tile reads/layout/write and odd-prefix shuffle are separately exposed.
        components=old['components_seconds']
        transpose=components['read']*stride+components['layout']*memory+components['write']*write
        original=case['LocalSeconds']
        case['LocalSeconds']=sum(budgets[k]*kernel[k] for k in budgets)+residual*residual_ratio+transpose
        cache=case.get('SerializedCache')
        if cache:
            cache['TileFileReadSecondsPerValue']*=stride
            cache['ShuffleFileReadSecondsPerValue']*=stride
            cache['CachedReadSecondsPerValue']*=memory
            cache['PrepareBytesPerSecond']/=memory
            cache['FlushBytesPerSecond']/=write
            cache['Provenance']+=';portable component profiles '+reference.digest+'/'+target.digest
            cache['Uncertainty']+=';small-file/copy-to-cache transfer is a hypothesis,not a full cache measurement'
        case['Provenance']+=';portable component profiles '+reference.digest+'/'+target.digest
        case['Uncertainty']+=';hardware residual split25% CPU/25% copy/50% sequential I/O is assumed;Taylor kernel share50%;within-range inverse-worker interpolation;no statistical bound'
        ledger.append(dict(source_seconds=original,seconds=case['LocalSeconds'],native_budgets=budgets,
                           residual_seconds=residual,residual_ratio=residual_ratio,kernel_ratios=kernel,
                           transpose_seconds=transpose,transpose_ratios=dict(read=stride,layout=memory,write=write)))
    environment=f'portable-profile-{target.digest}-ref-{reference.digest};state={state};transfer={transfer:g};'+config['Environment']
    out['Environment']=out['Model']['Environment']=environment
    return out,dict(reference_sha256=reference.digest,target_sha256=target.digest,transfer=transfer,components=ledger,
                    assumptions='Residual25% CPU product/25% copy/50% sequential I/O;half Taylor kernel;sync-write proxy;small probes to whole phases unmeasured;transport unchanged.')
