#!/usr/bin/env python3
"""Independent complete/source/oracle checks and held-out cost residuals."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))


def prediction(case,prefix_fraction,full_fraction):
    p0,p1=case['Prefix'];f0,f1=case['Full']
    interp=lambda a,b,f,key:(1-f)*a[key]+f*b[key]
    return case['FixedSeconds']+2*interp(p0,p1,prefix_fraction,'ForwardSeconds')+interp(p0,p1,prefix_fraction,'InverseSeconds')+interp(f0,f1,full_fraction,'ForwardSeconds')+interp(f0,f1,full_fraction,'InverseSeconds')


def analyze():
    receipt=json.loads((HERE/'submission.json').read_text());out=HERE/'runs'/receipt['name']
    shared=runpy.run_path(str(ROOT/'experiments/streaming-client-cli/analyze.py'))
    shared['analyze'](HERE,receipt['name'],receipt['job_id'],STUDY['CONFIG'])
    r=json.loads((out/'results.json').read_text());STUDY['verify_components'](r['cases'])
    assert r['model']==STUDY['make_model'](r['cases'],r['revision'])==json.loads((out/'runtime-model.json').read_text())
    shared['verify_files']({item['path']:item for item in r['libraries'].values()},phase='model-library-seals')
    residuals=[]
    for case in r['model']['Cases']:
        backend=case['Options']['Backend']
        for name,fraction in [('baseline',0),('full',1),('half',.5)]:
            row=next(x for x in r['cases'] if x['label']==name+'-'+backend)
            observed=row['fresh']['result']['TotalSeconds'];predicted=prediction(case,fraction,fraction)
            residuals.append(dict(backend=backend,label=name,predicted_API_seconds=predicted,observed_API_seconds=observed,relative_error_percent=100*(predicted/observed-1)))
    assert len(r['selected'])==2
    for row in r['selected']:
        b=row['backend']
        for mode,report in ((mode,row[mode])for mode in ('dry','fresh','reuse')):
            assert report==json.loads((out/f'selected-{b}-{mode}.json').read_text())
        fresh,reuse=row['fresh'],row['reuse'];ranking=fresh['runtime_ranking']
        assert ranking['Choices'][0]['Plan']==fresh['plan']==row['dry']['plan']
        assert fresh['result']['SHA256']==reuse['result']['SHA256']==r['fixture']['output_sha256']
        assert reuse['result']['Recovered'] and reuse['result']['BackendSetupSeconds']==0
        assert fresh['result']['Encoding']==reuse['result']['Encoding']
        assert Path(fresh['cpu_profile']).stat().st_size>0 and Path(reuse['cpu_profile']).stat().st_size>0
        STUDY['components'](fresh)
        observed=fresh['result']['TotalSeconds'];predicted=ranking['Choices'][0]['Estimate']['Seconds']
        residuals.append(dict(backend=b,label='selected',predicted_API_seconds=predicted,observed_API_seconds=observed,relative_error_percent=100*(predicted/observed-1),uncalibrated=ranking['Uncalibrated']))
    result=dict(status='verified',job_id=r['job_id'],revision=r['revision'],residuals=residuals,scope='Genuine small s10 CPU/GPU complete composition/selection,not full-size calibration,statistical bound or automatic-default promotion.')
    (out/'model-analysis.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(result,indent=2))


if __name__=='__main__':analyze()
