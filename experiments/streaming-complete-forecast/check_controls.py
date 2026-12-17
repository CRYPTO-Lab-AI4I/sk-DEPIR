#!/usr/bin/env python3
"""Verify packed policy reproduction and unchanged public configuration limits."""
import hashlib
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
if __name__ == '__main__':
    paths = {name: HERE / 'runs' / name / 'grid.json'
             for name in ('forecast-06', 'forecast-08', 'packed-control-01')}
    rows = {name: json.loads(path.read_text()) for name, path in paths.items()}
    key = lambda row: (row['s'], row['backend'], row['family'], row['RAM_GiB'], row['reserve_percent'])
    earlier = {key(row): row for row in rows['forecast-06']}
    assert len(rows['forecast-08']) == 135 and len(rows['packed-control-01']) == 27
    for row in rows['packed-control-01']:
        assert abs(row['nominal_choice']['Estimate']['Seconds'] -
                   earlier[key(row)]['nominal_choice']['Estimate']['Seconds']) < 1e-8
    configs = [json.loads(p.read_text()) for p in
               (HERE / 'runs/forecast-08').glob('selection-s*.json')]
    assert len(configs) == 30
    assert all(len(c['Variants']) <= 16 and len(c['Model']['Cases']) <= 128 for c in configs)
    result = dict(status='passed', packed_control_matches_prior_rows=27,
                  combined_configs=30, max_variants=max(len(c['Variants']) for c in configs),
                  max_cost_cases=max(len(c['Model']['Cases']) for c in configs),
                  source_sha256={name: hashlib.sha256(path.read_bytes()).hexdigest()
                                 for name, path in paths.items()},
                  scope='Offline hypothesis reproduction and public bounds,not runtime validation.')
    (HERE / 'runs/packed-control-01/comparison.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result))
