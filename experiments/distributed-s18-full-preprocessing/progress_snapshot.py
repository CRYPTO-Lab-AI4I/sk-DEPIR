#!/usr/bin/env python3
"""Reproduce a requested partial progress review;no scheduler calls or waiting."""
import argparse,datetime,json,statistics
from pathlib import Path
HERE=Path(__file__).resolve().parent
p=argparse.ArgumentParser(description=__doc__)
p.add_argument('--cutoff',type=float,required=True,help='rank0 elapsed-seconds cutoff')
p.add_argument('--allocation-elapsed',type=float,required=True)
p.add_argument('--output',type=Path,required=True)
a=p.parse_args()
run=HERE/'runs/full-03';metadata=json.loads((run/'results.json').read_text())
rows=[]
with (run/'s18-0.stdout.log').open() as stream:
    for line in stream:
        row=json.loads(line)
        if row.get('elapsed_seconds',0)>a.cutoff: break
        rows.append(row)
commits=[r for r in rows if r.get('kind')=='workflow-checkpoint']
root=[r for r in commits if r['record']['stage']=='root']
newton=[r for r in commits if r['record']['stage'].startswith('newton-')]
assert len(root)==1 and newton
n,k=root[0]['record']['n'],root[0]['record']['k']
known=1;expected=[]
while known<n-k:
    known=min(2*known,n-k);expected.append(known)
assert [r['record']['prefix'] for r in newton]==expected[:len(newton)]
intervals=[(b['elapsed_seconds']-a['elapsed_seconds'])/60 for a,b in zip(newton,newton[1:])]
latest=newton[-1];median=statistics.median(intervals[-7:])
current_elapsed=(a.cutoff-latest['elapsed_seconds'])/3600
remaining=(len(expected)-len(newton))*median/60-current_elapsed
observed=datetime.datetime.fromisoformat('2026-12-01T17:26:42+01:00')+datetime.timedelta(seconds=a.allocation_elapsed)
result=dict(scope='Provisional live checkpoint/cadence review;no independent payload checksum replay or final success claim',job_id='85695',
 revision=metadata['revision'],observed_local=observed.isoformat(),allocation_elapsed_hours=a.allocation_elapsed/3600,
 rank0_cutoff_seconds=a.cutoff,root_checkpoint=True,root_checkpoint_rank_elapsed_hours=root[0]['elapsed_seconds']/3600,
 completed_newton_rounds=len(newton),total_newton_rounds=len(expected),current_newton_round=len(newton)+1,
 latest_prefix=latest['record']['prefix'],recent_round_minutes=intervals[-7:],recent_median_minutes=median,
 generator_remaining_hours_at_recent_cadence=max(0,remaining),
 planning_remaining_hours=[15,20],
 planning_finish_local=[(observed+datetime.timedelta(hours=h)).isoformat() for h in [15,20]],
 projection_method='About10–12h generator including growth allowance;verification/spectrum/publication/readback unmeasured,allow several more hours;rounded15–20h planning range,not a bound',
 uncertainty='Large-prefix checkpoint costs/final I/O or failures may exceed estimate;preprocessing89h/controller94h/scheduler95h ceilings unchanged')
a.output.write_text(json.dumps(result,indent=2)+'\n')
print(json.dumps(result,indent=2))
