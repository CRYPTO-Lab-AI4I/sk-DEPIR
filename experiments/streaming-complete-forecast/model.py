"""Explicit projection assumptions over saved complete and coupled-stage evidence."""
import copy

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
