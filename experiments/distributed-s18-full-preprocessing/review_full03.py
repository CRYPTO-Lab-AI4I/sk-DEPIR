#!/usr/bin/env python3
"""Review completed 85695 evidence; use job-side full payload readback, not a rerun."""
import gzip
import hashlib
import json
from pathlib import Path
import runpy
import tempfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
RUN = HERE / 'runs/full-03'
GIB = 1 << 30


def rows(name):
    """Allow lossless compression of closed logs without changing review inputs."""
    path = RUN / name
    opener = path.open if path.exists() else lambda: gzip.open(str(path) + '.gz', 'rt')
    with opener() as stream:
        for line in stream:
            yield json.loads(line)


def main():
    record = json.loads((RUN / 'results.json').read_text())
    receipt = json.loads((HERE / 'submission-full-03.json').read_text())
    assert record['job_id'] == receipt['job_id'] == '85695'
    assert record['status'] == 'passed' and record['revision'] == receipt['source_revision']
    snapshot = runpy.run_path(str(ROOT / 'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory() as temporary:
        assert snapshot(record['revision'], Path(temporary)) == record['source_sha256']
    assert all(c['exit_code'] == 0 for c in record['commands'])
    cache = Path(record['cache'])
    publication = record['s18_publication']
    assert publication == json.loads((cache / 's18/s18-publication.json').read_text())
    assert publication['identity_verified'] is True
    header = publication['header']
    assert (header['Spec']['FieldDegree'], header['N'], header['K']) == (18, 1 << 36, 16300262095)
    files = publication['files']
    assert {f['name'] for f in files} == {'s18-code.bin', 's18-generator.bin', 's18-archive.raw'}
    for item in files:
        assert (cache / 's18' / item['name']).stat().st_size == item['bytes']
    # The runner records publication only after independent streaming SHA readback.
    # Repeating that ~889 GiB read here would add no independent arithmetic check.
    events = list(rows('progress.jsonl'))
    verification = [e for e in events if e['phase'] == 'verify-s18']
    assert verification[0]['event'] == 'started' and verification[-1]['event'] == 'completed'
    expected = runpy.run_path(str(HERE.parent / 'distributed-host-admission/reference.py'))['REFERENCE']
    for arm in ('s8', 's8-resume'):
        assert record[arm + '_publication']['header'] == expected['header']
        for item in record[arm + '_publication']['files']:
            assert item == expected['files'][item['name']]
            payload = (cache / arm / item['name']).read_bytes()
            assert len(payload) == item['bytes'] and hashlib.sha256(payload).hexdigest() == item['sha256']
    workers = []
    root_seconds = final_newton_seconds = None
    for rank in range(16):
        log = list(rows(f's18-{rank}.stdout.log'))
        assert all(e.get('rank', rank) == rank for e in log)
        result, = [e for e in log if e['kind'] == 'workflow-result']
        complete, = [e for e in log if e['kind'] == 'job-complete']
        recovery, = [e for e in log if e['kind'] == 'cached-discovery']
        assert recovery['verified'] and recovery['source_sha256'] == receipt['recovery']['source_sha256']
        assert result['identity_verified'] and result['resumed'] and not result['reference_input']
        assert result['refinement']['Steps'] == 36
        assert sum(result['root_counts']) == header['K'] + 16
        commits = [e for e in log if e['kind'] == 'workflow-checkpoint']
        assert len(commits) == 37 and commits[0]['record']['stage'] == 'root'
        prefix = 1
        for commit in commits[1:]:
            prefix = min(2 * prefix, header['N'] - header['K'])
            assert commit['record']['prefix'] == prefix
            assert commit['record']['stage'] == 'newton-' + str(prefix)
        assert prefix == header['N'] - header['K']
        for commit in commits:
            metadata = commit['record']
            assert json.loads((cache / 's18' / ('s18-' + metadata['stage'] + '-commit.json')).read_text()) == metadata
        if rank == 0:  # Publication is written and announced by the coordinator.
            published, = [e for e in log if e['kind'] == 'workflow-publication']
            assert published['record'] == publication
        proofs = [e for e in log if e['kind'] == 'proof-summary']
        assert len(proofs) == 4 and all(e['complete'] for e in proofs)
        profile = RUN / f's18-{rank}.pprof'
        if not profile.exists():
            profile = cache / 'raw-evidence' / profile.name
        assert profile.stat().st_size > 0
        workers.append(dict(rank=rank, peak_RSS_GiB=max(e.get('peak_rss_bytes', 0) for e in log) / GIB,
                            seconds=complete['seconds'], profile_bytes=profile.stat().st_size))
        if rank == 0:
            root_seconds = commits[0]['elapsed_seconds']
            final_newton_seconds = commits[-1]['elapsed_seconds']
    accounting = (RUN / 'accounting.txt').read_text().splitlines()
    columns = accounting[0].split('|')
    allocation, = [dict(zip(columns, line.split('|'))) for line in accounting[1:]
                   if line.split('|')[0] == '85695']
    assert allocation['State'] == 'COMPLETED' and allocation['ExitCode'] == '0:0'
    command = next(c for c in record['commands'] if c['label'] == 's18')
    prefix = 1 << (2 * header['K'] - 2).bit_length()
    resident_code = 4 * (header['K'] + 1) + 8 * header['N']
    workspace = 8 * max(2 * prefix, header['N']) + 4 * header['K'] + 8 * header['N']
    assert prefix * 2 <= header['N']
    readiness = dict(
        resident_code_GiB=resident_code / GIB,
        wide_CPU_workspace_GiB=workspace / GIB,
        message_GiB=4 * header['K'] / GIB,
        resident_CPU_principal_arrays_GiB=(resident_code + workspace + 4 * header['K']) / GIB,
        packed_output_GiB=header['N'] * 18 / 8 / GIB,
        status='No full s18 encoding run. Existing full runner is s17-specific; lower-memory wide CPU or multi-node GPU client encoding needs implementation/integration and admission.',
        sources=['encoding/liftrs-cpp/wide_online.hpp', 'encoding/liftrs-shared/scaling_wide_cpp.go',
                 'experiments/s17-full-encoding/probe.go.txt', 'experiments/s17-full-encoding/run.py'])
    analysis = dict(status='passed', job_id='85695', revision=record['revision'],
        source_files_verified=len(record['source_sha256']), workers=workers,
        controller_seconds=record['elapsed_seconds'], full_s18_command_seconds=command['seconds'],
        allocation_seconds=int(allocation['ElapsedRaw']),
        allocated_GPU_hours=16*int(allocation['ElapsedRaw'])/3600,
        scheduler_end_local=allocation['End'],
        root_checkpoint_rank_seconds=root_seconds,
        newton_36_rounds_seconds=final_newton_seconds-root_seconds,
        final_identity_spectrum_publication_seconds=workers[0]['seconds']-final_newton_seconds,
        final_payload_readback_seconds=verification[-1]['elapsed_seconds']-verification[0]['elapsed_seconds'],
        maximum_logged_RSS_GiB=max(w['peak_RSS_GiB'] for w in workers),
        sum_worker_individual_peak_RSS_GiB=sum(w['peak_RSS_GiB'] for w in workers),
        final_payload_GiB=sum(f['bytes'] for f in files) / GIB,
        publication=publication, encoding_readiness=readiness,
        scope='Recovered completed discovery; root rebuilt, all36 Newton rounds, identity/spectrum/publication and job-side independent SHA readback passed. No repeated cold discovery or full encoding.',
        limitations='RSS is per-process high-water evidence, not whole-node/cgroup peak; sum of peaks is not simultaneous. GPU peak not independently sampled. Final large payloads not rehashed during review.')
    (RUN / 'analysis.json').write_text(json.dumps(analysis, indent=2) + '\n')
    print(json.dumps({k: v for k, v in analysis.items() if k not in ('workers', 'publication')}, indent=2))


if __name__ == '__main__':
    main()
