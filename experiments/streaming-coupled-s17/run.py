#!/usr/bin/env python3
"""Direct field17 budget fractions plus paired field18 order checks."""
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
OLD=runpy.run_path(str(ROOT/'experiments/streaming-coupled-cache/run.py'))
COMMON,BASE=OLD['COMMON'],OLD['BASE']
CHOICES=(('serialized',0),('serialized',14),('serialized',22),('serialized',30),('serialized',46),('serialized',50),('serialized',62),('serialized',100),('native',9),('native',14),('native',19),('native',29),('native',39),('native',100))
ORDER=(('serialized',0),('serialized',3),('native',3),('serialized',16))
NUMERICAL='TestStreamingCoupledS17Profile'


def verify(rows):
    assert len(rows)==44
    OLD['verify_rows'](rows[:28],fields=(17,),choices=CHOICES)
    OLD['verify_rows'](rows[28:],fields=(18,),choices=ORDER+ORDER[::-1])
    assert all(r['probe_group']=='s17-grid'and r['repeat']==0 for r in rows[:28])
    assert all(r['probe_group']=='s18-order'and r['repeat']==i//8 for i,r in enumerate(rows[28:]))
    return rows


def summarize(rows,labels=None):
    result=OLD['summarize'](rows[:28])
    for backend in('cpu','cuda'):
        group=[r for r in rows[28:]if r['backend']==backend]
        baseline=sum(r['seconds']for r in group if r['coverage_percent']==0)/2
        for fmt,percent in ORDER:
            samples=[r['seconds']for r in group if(r['format'],r['coverage_percent'])==(fmt,percent)]
            assert len(samples)==2
            result.append(dict(s=18,backend=backend,format=fmt,coverage_percent=percent,mean_seconds=sum(samples)/2,min_seconds=min(samples),max_seconds=max(samples),change_percent=100*((sum(samples)/2)/baseline-1),scope='Two opposite-order samples,not a confidence bound'))
    return result


COMMON['workload'].__globals__.update(verify=verify,NUMERICAL=NUMERICAL,NUMERICAL_SECONDS=900,LABEL='coupled-s17')
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    COMMON['workload'](run,source,cache,out,record,env,go)
    record['scope']='Synthetic coupled five-FFT coefficient operator at real field17,2^22 full/2^21 prefix elements,CPU/GPU fractions covering16–64GiB predictions and the half-workspace threshold. Field18 paired forward/reverse order at zero,serialized3%,native3%,serialized16%. Independent tiny direct-Go proofs and large resident-matrix/Go-product oracle;not canonical preprocessing/full encoding. Profiles/resources/each completed sample retained.'


if __name__=='__main__':
    COMMON['CHECK'](OLD['QUICK'],OLD['ORDINARY'],NUMERICAL)
    BASE['main'](workload)
