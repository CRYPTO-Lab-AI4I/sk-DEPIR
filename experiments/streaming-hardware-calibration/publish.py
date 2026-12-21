#!/usr/bin/env python3
"""Readable units over verified97901 evidence;no new numerical execution."""
import json
from pathlib import Path
import runpy
HERE=Path(__file__).resolve().parent


def main():
    receipt=json.loads((HERE/'submission.json').read_text())
    out=HERE.parent.parent/receipt['results']
    analysis=json.loads((out/'analysis.json').read_text())
    record=json.loads((out/'results.json').read_text())
    profile=runpy.run_path(str(HERE.parent/'streaming-local-config/hardware_profile.py'))['Profile'](out/'profile.json')
    assert analysis['status']=='verified' and analysis['job_id']==receipt['job_id']==record['job_id']
    assert analysis['profile_sha256']==profile.digest and record['status']=='passed'
    p=profile.data
    kernels=[]
    for s in (17,18):
        for backend,workers in [('cpu',1),('cpu',4),('cpu',16),('cuda',4)]:
            points=[x for x in p['Points'] if (x['S'],x['Backend'],x['Workers'])==(s,backend,workers)]
            assert len(points)==4
            kernels.append(dict(s=s,backend=backend,workers=workers,
                batch_MiB=points[0]['Units']*8/(1<<20),
                ns_per_value={x['Kind']:x['SecondsPerUnit']*1e9 for x in points}))
    services=[dict(kind=x['Kind'],location=x['Location'],MiB_per_second=1/x['SecondsPerUnit']/(1<<20))
              for x in p['Points'] if x['Backend']=='host']
    calibration=next(c for c in record['commands'] if c['label']=='calibration')
    selections=[]
    for row in json.loads((out/'selection.json').read_text()):
        c=row['choice'];options=c['Plan']['Numerical']['Options']
        selections.append(dict(ram_GiB=row['ram_gib'],offered_backends=row['offered_backends'],
            backend=options['Backend'],workers=options['Workers'],seconds=c['Estimate']['Seconds'],
            host_payload_GiB=c['Plan']['HostBytes']/(1<<30),
            device_payload_MiB=c['Plan']['Numerical']['DeviceBytes']/(1<<20),
            private_disk_GiB=c['Plan']['LocalFileBytes']/(1<<30),
            transpose_readers=options['Full']['TransposeReaders'],
            cache=options.get('ResidentScope','none'),uncalibrated=row['uncalibrated']))
    result=dict(status='verified',job_id=receipt['job_id'],revision=receipt['revision'],
        reference_profile='runs/calibration-01/profile.json',profile_sha256=profile.digest,
        environment='HPC Intel Xeon6710E;16 allocated CPU cores,GOMAXPROCS4;one H200 NVL;local XFS workspace,NFS residual',
        workflow_seconds=record['elapsed_seconds'],profile_seconds=p['Seconds'],
        process_calibration_seconds=calibration['seconds'],calibration_peak_RSS_MiB=calibration['peak_RSS_bytes']/(1<<20),
        build_inclusive_peak_RSS_MiB=max(c['peak_RSS_bytes'] for c in record['commands'])/(1<<20),
        maximum_owned_device_MiB=max(x.get('OwnedDeviceBytes',0) for x in p['Points'])/(1<<20),
        kernel_points=kernels,service_points=services,s18_conditional_selections=selections,
        limitations='Kernel medians from3 samples,16 vectors;forward/inverse averaged except one-way product;GPU includes synchronous transfers. Service probes16MiB,warm/advised states are not whole-workspace/cold-device measurements. Selection times are profile-backed cost hypotheses,not full encoding;100MiB/s input/output assumed;residual/Taylor shares and half transfer explicit. No laptop or full s18 encoding validation.')
    (out/'publication.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({k:v for k,v in result.items() if k not in ('kernel_points','service_points','s18_conditional_selections')},indent=2))


if __name__=='__main__':main()
