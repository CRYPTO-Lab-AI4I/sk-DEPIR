"""Explicit projection assumptions over saved complete and coupled-stage evidence."""
import copy
import math
from collections import defaultdict

GIB=1<<30

def stage_scale(source_s,target_s,stage):
    """N log N reference; coefficient arithmetic gains a wide-slot factor at s17."""
    value=4.0**(target_s-source_s)*target_s/source_s
    if stage=='coefficient':value*=(2 if target_s>=17 else 1)/(2 if source_s>=17 else 1)
    return value


def baseline(anchor,target_s,path):
    r=anchor['result'];s=r['Plan']['Header']['Spec']['FieldDegree'];e=r['Encoding']
    return dict(CoefficientSeconds=e['CoefficientSeconds']*stage_scale(s,target_s,'coefficient'),OutputSeconds=e['OutputSeconds']*stage_scale(s,target_s,'output'),SetupSeconds=r['BackendSetupSeconds']+r['InputAdmissionSeconds'],Provenance=path,SourceS=s,MeasuredAtTarget=s==target_s)


def coupled_curves(workspace,native,backend):
    """shortcut: fraction response transfers from s10; replace after wide coupled profiles."""
    file=next(r for r in workspace if r['backend']==backend and r['case']=='file')
    base=file['seconds'];n=file['plan']['Header']['N']
    curves={}
    for fmt in ('serialized','native'):
        points={0.0:1.0}
        rows=([r for r in workspace if r['backend']==backend and r['case'].startswith('pipeline-')]if fmt=='serialized'else[r for r in native if r['backend']==backend and r['plan']['Options']['ResidentFormat']=='native'])
        width=3 if fmt=='serialized' else 4
        for row in rows:points[row['plan']['ResidentPoolBytes']/(n*width)]=row['seconds']/base
        curves[fmt]=[dict(Fraction=k,Ratio=v)for k,v in sorted(points.items())]
    return curves


def prediction_checks(anchors):
    """Historical cross-schedule checks,not controlled held-out calibration."""
    rows=[]
    for earlier,later in (('gpu16','gpu17native'),('cpu15','cpu17')):
        a,b=anchors[earlier],anchors[later]
        pred=baseline(a,b['result']['Plan']['Header']['Spec']['FieldDegree'],earlier)
        seconds=pred['CoefficientSeconds']+pred['OutputSeconds'];measured=b['result']['Encoding']['TotalSeconds']
        rows.append(dict(source=earlier,target=later,predicted_encoding_seconds=seconds,measured_encoding_seconds=measured,error_percent=100*(seconds/measured-1),scope='Historical cross-schedule/field/implementation check;not isolated RAM validation or an uncertainty bound.'))
    return rows


def measured_width_curves(rows,target_s,backend):
    """Use field-matched coupled response;s17 temporarily proxies the same 8/5-byte s18 layout."""
    source_s=target_s if any(r['s']==target_s for r in rows) else 18
    selected=[r for r in rows if r['s']==source_s and r['backend']==backend]
    zero=next(r for r in selected if r['coverage_percent']==0)
    curves={}
    for fmt in ('serialized','native'):
        points={0.0:1.0}
        for row in selected:
            if row['format']!=fmt:continue
            width=row['native_width']if fmt=='native'else row['stored_width']
            points[row['cache_bytes']/(row['elements']*width)]=row['seconds']/zero['seconds']
        curves[fmt]=[dict(Fraction=k,Ratio=v)for k,v in sorted(points.items())]
    return source_s,curves


def combined_width_evidence(original, direct):
    """Normalize within each run,then average every observation at each coverage.

    s17 uses only direct-field evidence. For s18 retain the original and both
    opposite-order repeats. Range describes observed variation,not a confidence
    bound. Missing coverage remains missing;no monotonic smoothing is applied.
    """
    groups=defaultdict(list)
    for label,rows in (("96875",original),("96878",direct)):
        for row in rows:
            if row['s']==17 and label!='96878':continue
            repeat=row.get('repeat',0)
            baseline=next(r['seconds']for r in rows if r['s']==row['s']and r['backend']==row['backend']and r['coverage_percent']==0 and r.get('repeat',0)==repeat)
            groups[(row['s'],row['backend'],row['format'],row['coverage_percent'])].append(dict(job=label,repeat=repeat,ratio=row['seconds']/baseline,row=row))
    rows,evidence=[],[]
    for (s,backend,fmt,percent),samples in sorted(groups.items()):
        ratios=[r['ratio']for r in samples]
        row=copy.deepcopy(samples[0]['row'])
        row['seconds']=sum(ratios)/len(ratios) # Dimensionless normalized response.
        rows.append(row)
        evidence.append(dict(s=s,backend=backend,format=fmt,coverage_percent=percent,mean_ratio=row['seconds'],min_ratio=min(ratios),max_ratio=max(ratios),samples=[{k:v for k,v in sample.items()if k!='row'}for sample in samples]))
    return rows,evidence


def arithmetic_phase_evidence(anchor, target_s, verified):
    """Potential row/column savings before an explicitly assumed native-work share.

    Complete phase clocks include I/O and packing. Callback ratios only price
    their native portion; they do not measure that portion or cache interaction.
    No Taylor, pointwise, setup, output or transport gain is inferred.
    """
    phases=anchor['result']['Encoding']['Coefficients']
    source_s=anchor['result']['Plan']['Header']['Spec']['FieldDegree']
    scale=stage_scale(source_s,target_s,'coefficient')
    eligible=savings=0.0
    evidence=[]
    for columns,name in ((False,'Rows'),(True,'Columns')):
        rows=[r for r in verified['rows']if r['s']==target_s and r['backend']=='cpu'and r['columns']==columns]
        if not rows:raise ValueError('missing field-matched CPU callback evidence')
        ratio=sum(r['candidate_seconds']for r in rows)/sum(r['baseline_seconds']for r in rows)
        seconds=phases[name]/1e9*scale
        eligible+=seconds;savings+=seconds*(1-ratio)
        evidence.append(dict(phase=name,phase_seconds=seconds,callback_ratio=ratio,calls=len(rows)))
    if not 0<=savings<=eligible:raise ValueError('arithmetic evidence requires nonnegative savings')
    return dict(EligibleSeconds=eligible,ArithmeticSavingsSeconds=savings,Evidence=evidence)


def union_phase_evidence(anchor,target_s,backend,verified):
    """Taylor-only response; retain all cache samples,never choose best totals.

    This is field/backend matched but synthetic geometry differs from complete
    encoding. A separate explicit transfer fraction bounds the modeled use; it
    is an assumption,not fitted confidence. Transpose variation earns no credit.
    """
    rows=[r for r in verified['rows']if r['s']==target_s and r['backend']==backend]
    if len(rows)!=2:raise ValueError('missing matched union/cache evidence')
    old=sum(r['phase_seconds']['Taylor']['packed']for r in rows)
    new=sum(r['phase_seconds']['Taylor']['union']for r in rows)
    ratio=new/old
    if not 0<ratio<1:raise ValueError('union projection needs positive Taylor-only evidence')
    source_s=anchor['result']['Plan']['Header']['Spec']['FieldDegree']
    seconds=anchor['result']['Encoding']['Coefficients']['Taylor']/1e9*stage_scale(source_s,target_s,'coefficient')
    return dict(EligibleSeconds=seconds,SavingsSeconds=seconds*(1-ratio),Ratio=ratio,
                Evidence=[dict(coverage_percent=r['coverage_percent'],packed_taylor_seconds=r['phase_seconds']['Taylor']['packed'],union_taylor_seconds=r['phase_seconds']['Taylor']['union'],complete_change_percent=r['change_percent'])for r in rows])


def codec_phase_evidence(target_s, backend, codec, verified):
    """Union/clmul Taylor response only; no credit for noisy complete ratios.

    Equal-weight phase sums retain both zero/partial-cache observations. The
    caller applies this ratio to the remaining Taylor time after union savings,
    never to the original packed phase a second time. Geometry/cache transfer is
    still an explicit assumption. Missing coverage cannot borrow another field.
    """
    if codec not in ('native', 'native-decode'):
        raise ValueError('explicit native codec required')
    rows = [r for r in verified['rows'] if r['s'] == target_s and
            r['backend'] == backend and r['codec'] == codec]
    coverage = {0, 30 if target_s == 17 else 16}
    if len(rows) != 2 or {r['coverage_percent'] for r in rows} != coverage:
        raise ValueError('missing matched codec/cache evidence')
    old = sum(r['phase_seconds']['Taylor']['go'] for r in rows)
    new = sum(r['phase_seconds']['Taylor']['native'] for r in rows)
    if not old > 0 or not new > 0:
        raise ValueError('positive Taylor clocks required')
    return dict(Ratio=new/old, Evidence=[dict(
        coverage_percent=r['coverage_percent'],
        go_taylor_seconds=r['phase_seconds']['Taylor']['go'],
        native_taylor_seconds=r['phase_seconds']['Taylor']['native'],
        complete_change_percent=r['change_percent']) for r in rows])


def layout_phase_evidence(anchor, target_s, backend, arithmetic, rows):
    """Only measured64-MiB layout savings, normalized by selected scalar phase.

    Callback/I/O/flush variation earns no gain. Prefix geometry/cache transfer
    remains an explicit caller assumption. Keep negative layout responses too.
    """
    phases = anchor['result']['Encoding']['Coefficients']
    source_s = anchor['result']['Plan']['Header']['Spec']['FieldDegree']
    scale = stage_scale(source_s, target_s, 'coefficient')
    result = []
    for columns, name in ((False, 'Rows'), (True, 'Columns')):
        groups = [[r for r in rows if r['s'] == target_s and r['words'] == 1 << 23
                   and r['columns'] == columns and r['vector_layout'] == layout]
                  for layout in ('scalar', 'native')]
        if any(len(g) != 2 or len({r['first'] for r in g}) != 2 for g in groups):
            raise ValueError('missing matched64-MiB layout/origin evidence')
        samples = [[v['file_phase'] for r in g for v in r['samples'] if v['backend'] == backend]
                   for g in groups]
        if any(len(g) != 4 for g in samples):
            raise ValueError('missing layout backend/direction evidence')
        old = sum(v['layout_seconds'] for v in samples[0])
        new = sum(v['layout_seconds'] for v in samples[1])
        total = sum(v['phase_seconds'] for v in samples[0])
        if not all(math.isfinite(x) for x in (old,new,total)) or not total > 0 or not 0 <= old <= total or new < 0:
            raise ValueError('invalid layout clocks')
        phase = phases[name] / 1e9 * scale
        arith = next((e for e in arithmetic['Evidence'] if e['phase'] == name), None)
        result.append(dict(PhaseSeconds=phase,
            EligibleSeconds=phase if backend == 'cpu' else 0,
            ArithmeticSavingsSeconds=phase*(1-arith['callback_ratio']) if arith else 0,
            Fraction=(old-new)/total,
            Evidence=dict(phase=name,scalar_layout_seconds=old,native_layout_seconds=new,
                          scalar_phase_seconds=total,samples=4,word_batch_bytes=64<<20)))
    return result
