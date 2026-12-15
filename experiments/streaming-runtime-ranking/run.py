#!/usr/bin/env python3
"""Offline ranking validation and same-shape retention interpolation checks."""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import subprocess
import time

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


def interpolation_checks(rows):
    """Hold out quarter/half retention, interpolate only within exact geometry."""
    checks = []
    for offset in (0, 4):
        curve = rows[offset:offset+4]
        for backend in ('cpu', 'cuda-hybrid'):
            mean = lambda row: sum(x['total_seconds'] for x in row['samples'] if x['backend'] == backend)/2
            start, end = mean(curve[0]), mean(curve[-1])
            for row in curve[1:3]:
                fraction = row['resident_bytes']/curve[-1]['resident_bytes']
                predicted = start+(end-start)*fraction
                measured = mean(row)
                checks.append(dict(s=row['s'], dimension=row['dimension'], backend=backend,
                                   resident_bytes=row['resident_bytes'], predicted_seconds=predicted,
                                   measured_seconds=measured,
                                   relative_error_percent=100*(predicted/measured-1)))
    return checks


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--name', default='offline-01')
    args = parser.parse_args()
    assert args.name.replace('-', '').isalnum(), 'fresh run name required'
    out = HERE/'runs'/args.name
    out.mkdir(parents=True, exist_ok=False)
    started = time.monotonic()
    r = dict(status='running', started_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),
             revision=subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip())
    def save():
        (out/'results.json').write_text(json.dumps(r, indent=2)+'\n')
    save()
    try:
        data = ROOT/'experiments/streaming-resident-width/runs/width-01'
        analysis = json.loads((data/'analysis.json').read_text())
        record = json.loads((data/'results.json').read_text())
        rows = json.loads((data/'cases.json').read_text())
        assert analysis['status'] == 'verified' and analysis['job_id'] == record['job_id'] == '95052'
        assert rows == record['cases'] and record['status'] == 'passed'
        r['interpolation'] = interpolation_checks(rows)
        assert len(r['interpolation']) == 8
        paths = [Path(__file__), ROOT/'encoding/liftrs-shared/streaming_runtime.go',
                 ROOT/'encoding/liftrs-shared/streaming_runtime_test.go', ROOT/'encoding/liftrs-shared/streaming_runtime_model.go', ROOT/'encoding/liftrs-shared/streaming_runtime_model_test.go', ROOT/'encoding/liftrs-shared/streaming_memory.go', data/'analysis.json', data/'results.json', data/'cases.json']
        anchors = ROOT/'experiments/streaming-memory-client/runs/memory-01'
        paths += [anchors/f'{setting}-{backend}-fresh.json' for backend in ('cpu', 'cuda') for setting in ('baseline', 'tile', 'fused')]
        model = ROOT/'experiments/streaming-runtime-model/runs/model-01'
        paths += [model/'runtime-model.json', model/'selected-cpu-fresh.json', model/'selected-cuda-fresh.json']
        r['input_sha256'] = {str(p.relative_to(ROOT)): hashlib.sha256(p.read_bytes()).hexdigest() for p in paths}
        go = ROOT/'.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go'
        env = dict(os.environ, GOCACHE='/tmp/sk-depir-go-cache', GOTOOLCHAIN='local',
                   CGO_ENABLED='0', GOMAXPROCS='2', GOPROXY='off', GOSUMDB='off')
        command = [str(go), 'test', '-json', './encoding/liftrs-shared', '-run', '^TestStreamingRuntime.*$', '-count=1', '-timeout=15s']
        r['command'] = command
        result = subprocess.run(command, cwd=ROOT, env=env, text=True, capture_output=True, timeout=25)
        (out/'ordinary-tests.jsonl').write_text(result.stdout)
        (out/'ordinary-tests.stderr.log').write_text(result.stderr)
        r['exit_code'] = result.returncode
        assert result.returncode == 0
        r['ranking'] = []
        r['phase_selection'] = []
        for line in result.stdout.splitlines():
            event = json.loads(line)
            message = event.get('Output', '')
            if 'RUNTIME_PHASE_SELECTION ' in message:
                r['phase_selection'].append(json.loads(message.split('RUNTIME_PHASE_SELECTION ', 1)[1]))
            if 'RUNTIME_RANKING ' in message:
                r['ranking'].append(json.loads(message.split('RUNTIME_RANKING ', 1)[1]))
        assert len(r['ranking']) == 6 and len(r['phase_selection']) == 2
        assert all(x['same_selected_options'] and x['calibrated_now'] > x['calibrated_before'] for x in r['phase_selection'])
        for offset in (0, 3):
            assert [x['selected'] for x in r['ranking'][offset:offset+3]] == ['baseline', 'baseline', 'fused']
        r.update(status='passed', scope='Offline policy test using six historical complete s10 CPU/GPU API-total anchors plus same-geometry component interpolation. No encoding/GPU allocation/new latency measurements;not a calibrated full-size automatic policy.')
    except BaseException as error:
        r.update(status='failed', error=repr(error))
        raise
    finally:
        r['elapsed_seconds'] = time.monotonic()-started
        save()
    print(json.dumps(dict(status=r['status'], ranking_cases=len(r['ranking']), interpolation_cases=len(r['interpolation']), elapsed_seconds=r['elapsed_seconds'])))


if __name__ == '__main__':
    main()
