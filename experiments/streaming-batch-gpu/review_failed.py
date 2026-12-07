#!/usr/bin/env python3
"""Verify90673 failed before CUDA work; retain partial fixture/profile evidence."""
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
RUN=HERE/'runs/tiles-01'
r=json.loads((RUN/'results.json').read_text())
receipt=json.loads((HERE/'submission-tiles-01.json').read_text())
assert r['status']=='failed' and r['job_id']==receipt['job_id']=='90673'
assert r['revision']==receipt['revision']
snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
with tempfile.TemporaryDirectory() as temporary:
    assert snapshot(r['revision'],Path(temporary))==r['source_sha256']
assert [c['label']for c in r['commands']]==['fixture-build','fixtures']
assert [c['exit_code']for c in r['commands']]==[0,2]
assert 'nil pointer dereference' in (RUN/'fixtures.log').read_text()
assert 'gpu_vector_fixture_test.go:48' in (RUN/'fixtures.log').read_text()
assert not (RUN/'normal.log').exists() and not (RUN/'cuda-build.log').exists()
cache=Path(r['cache'])
analysis=dict(status='failed fixture generation; no CUDA execution',job_id=r['job_id'],revision=r['revision'],
              elapsed_seconds=r['elapsed_seconds'],source_files_verified=len(r['source_sha256']),
              cause='Fixture called default17-limited base-field table constructor at s18 and dereferenced nil; opt-in earlier check skipped actual generation',
              gpu_cases_completed=0,profile_bytes=(RUN/'fixtures.pprof').stat().st_size,
              partial_fixture=dict(path=str(cache/'fields.bin'),bytes=(cache/'fields.bin').stat().st_size,sha256=hashlib.sha256((cache/'fields.bin').read_bytes()).hexdigest()),
              evidence_sha256={p.name:hashlib.sha256(p.read_bytes()).hexdigest()for p in RUN.iterdir()if p.is_file()and p.name!='analysis.json'},
              correction='Fixture-only explicit bounded18 constructor plus nil guard and always-on complete generation/readback regression; normal CPU lookup policy unchanged')
(RUN/'analysis.json').write_text(json.dumps(analysis,indent=2)+'\n')
print('Verified90673 pre-CUDA fixture failure; partial artifacts preserved; no numerical GPU result')
