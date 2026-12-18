#!/usr/bin/env python3
"""Render verified selected costs; retain each selected configuration's sensitivities.

This is a report renderer, not another runtime model. Values come from the exact
cohort/budget selected by the shared public selector, including retained caps.
"""
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent


def publication(out):
    analysis = json.loads((out / 'analysis.json').read_text())
    assert analysis['status'] == 'verified'
    rows = json.loads((out / 'forecast-selection.json').read_text())
    result = []
    for selected in rows:
        cohort = Path(selected['source_config']).parts[1]
        ram = int(Path(selected['source_config']).name.split('-')[2].removesuffix('GiB'))
        grid = json.loads((out / 'runs' / cohort / 'grid.json').read_text())
        choice = selected['choice']
        backend = choice['Plan']['Numerical']['Options']['Backend']
        match = [r for r in grid if r['s'] == selected['s'] and r['RAM_GiB'] == ram
                 and r['reserve_percent'] == 20 and r['backend'] == backend
                 and abs(r['nominal_choice']['Estimate']['Seconds']-choice['Estimate']['Seconds']) < 1e-8]
        assert len(match) == 1, (cohort, ram, selected['s'], backend)
        r = match[0]
        result.append(dict(s=selected['s'], RAM_GiB=selected['RAM_GiB'], available=selected['available'],
            seconds=choice['Estimate']['Seconds'], source_config=selected['source_config'],
            retained_cap_GiB=ram, options=choice['Plan']['Numerical']['Options'],
            cache_GiB=choice['Plan']['Numerical'].get('ResidentPoolBytes', 0)/(1 << 30),
            work_output_GiB=choice['Plan']['LocalFileBytes']/(1 << 30),
            sensitivity_seconds={key: r[key] for key in ('zero_arithmetic_gain_seconds',
                'union_zero_gain_seconds', 'union_full_gain_seconds', 'codec_zero_gain_seconds',
                'codec_full_gain_seconds', 'layout_zero_gain_seconds', 'layout_full_gain_seconds')}))
    assert len(result) == 30
    return dict(job_id=analysis['job_id'], revision=analysis['revision'], rows=result,
                scope='Verified metadata selection and conditional complete-cost predictions,not measured encoding.')


def table(rows):
    by = {(r['s'], r['RAM_GiB'], r['available']): r for r in rows}
    lines = ['| Total host RAM | s17 CPU compact | s17 GPU compact | s18 CPU compact | s18 GPU compact |',
             '|---|---|---|---|---|']
    for ram in (16, 24, 32, 48, 64):
        values = [by[s, ram, backend]['seconds']/3600 for s in (17, 18)
                  for backend in ('cpu-only', 'gpu-available')]
        lines.append(f'| {ram} GiB | ' + ' | '.join(f'{v:.2f} hours' for v in values) + ' |')
    return '\n'.join(lines)


if __name__ == '__main__':
    out = HERE / 'runs/phases-01'
    result = publication(out)
    (out / 'publication.json').write_text(json.dumps(result, indent=2)+'\n')
    (out / 'table.md').write_text(table(result['rows'])+'\n')
    print(table(result['rows']))
