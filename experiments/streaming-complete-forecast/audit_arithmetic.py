#!/usr/bin/env python3
"""Check arithmetic/cache interaction without refitting full-size unknown phase shares."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess

ROOT = Path(__file__).resolve().parents[2]
HERE = Path(__file__).resolve().parent
SOURCE = 'experiments/streaming-coupled-arithmetic/runs/coupled-01/analysis.json'


def checks(rows):
    result = []
    for s in (17, 18):
        selected = sorted((r for r in rows if r['s'] == s and r['backend'] == 'cpu'),
                          key=lambda r: r['coverage_percent'])
        assert len(selected) == 2 and selected[0]['coverage_percent'] == 0
        savings = [sum(r['phase_seconds'][p]['portable'] - r['phase_seconds'][p]['clmul']
                       for p in ('Rows', 'Columns')) for r in selected]
        assert savings[0] > 0
        result.append(dict(s=s, cached_coverage_percent=selected[1]['coverage_percent'],
                           uncached_row_column_savings_seconds=savings[0],
                           cached_row_column_savings_seconds=savings[1],
                           absolute_savings_change_percent=100*(savings[1]/savings[0]-1),
                           scope='Single paired coupled observation;supports additive phase modeling at these fractions,not universal independence or full-size native phase share.'))
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('name')
    args = parser.parse_args()
    assert args.name.replace('-', '').isalnum()
    out = HERE / 'runs' / args.name
    out.mkdir(parents=True, exist_ok=False)
    completed = subprocess.run(['python3', '-B', 'experiments/streaming-coupled-arithmetic/analyze.py'],
                               cwd=ROOT, text=True, capture_output=True, timeout=20)
    (out / 'verification.log').write_text(completed.stdout + completed.stderr)
    assert completed.returncode == 0
    raw = (ROOT / SOURCE).read_bytes()
    analysis = json.loads(raw)
    assert analysis['status'] == 'verified' and analysis['job_id'] == '96893'
    result = dict(status='passed', source=SOURCE, source_sha256=hashlib.sha256(raw).hexdigest(),
                  revision=subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip(),
                  checks=checks(analysis['rows']), forecast='forecast-06 unchanged',
                  decision='Retain explicit half-native-share scenario plus zero/full sensitivities. No GPU arithmetic gain inferred;Taylor/transpose/output untouched.')
    (out / 'results.json').write_text(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result, indent=2))

if __name__ == '__main__':
    main()
