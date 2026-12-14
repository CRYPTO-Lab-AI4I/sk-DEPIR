#!/usr/bin/env python3
"""Resolve unnamed leaf PCs in retained CPU/GPU Go profiles; no encoding runs."""
import bisect
import collections
import hashlib
import json
from pathlib import Path
import re
import subprocess

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
STUDY = ROOT / 'experiments/streaming-s17-candidate'
GO = ROOT / '.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go'


def command(argv):
    return subprocess.check_output([str(x) for x in argv], text=True, timeout=10)


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def parse_profile(raw):
    """Use pprof's raw view, preserving leaf weights and existing Go symbols."""
    samples, rest = raw.split('Locations\n', 1)
    locations, mappings = rest.split('Mappings\n', 1)
    assert 'samples/count cpu/nanoseconds' in samples
    weights = collections.Counter()
    for line in samples.splitlines():
        match = re.fullmatch(r'\s*(\d+)\s+(\d+):\s+([\d ]+)', line)
        if match:
            count, ns, stack = match.groups()
            assert int(count) * 10000000 == int(ns), 'unexpected sampling period'
            weights[int(stack.split()[0])] += int(ns)
    pcs = {}
    for match in re.finditer(r'^\s*(\d+): (0x[0-9a-f]+)(?: M=(\d+))?(.*)$', locations, re.M):
        key, pc, mapping, detail = match.groups()
        assert int(key) not in pcs
        pcs[int(key)] = (int(pc, 16), int(mapping or 0), detail.strip())
    assert weights and set(weights) <= set(pcs)
    return weights, pcs, mappings


def parse_symbols(text):
    """Accept only sized executable symbols; leave inter-function gaps unknown."""
    symbols = []
    for line in text.splitlines():
        match = re.fullmatch(r'([0-9a-f]+) ([0-9a-f]+) ([tTwW]) (.*)', line)
        if match:
            start, size, _, name = match.groups()
            if int(size, 16):
                symbols.append((int(start, 16), int(size, 16), name))
    assert symbols
    return sorted(symbols)


def aggregate(weights, pcs, symbols, mapping):
    starts = [row[0] for row in symbols]
    result = collections.Counter()
    gaps = 0
    for key, ns in weights.items():
        pc, owner, detail = pcs[key]
        if owner != mapping or detail != ':0:0 s=0':
            continue
        index = bisect.bisect_right(starts, pc) - 1
        if index >= 0:
            start, size, name = symbols[index]
            if start <= pc < start + size:
                result[name] += ns
                continue
        gaps += ns
    return result, gaps


def analyze(backend):
    receipt_path = STUDY / ('submission-' + backend + '-01.json')
    receipt = json.loads(receipt_path.read_text())
    out = STUDY / 'runs' / receipt['name']
    audit_receipt = json.loads((STUDY / ('verification-submission-' + backend + '.json')).read_text())
    audit_path = ROOT / audit_receipt['results']
    if audit_path.is_dir():  # Earlier GPU receipt names the directory, CPU names the JSON.
        audit_path /= 'results.json'
    audit = json.loads(audit_path.read_text())
    analysis = out / 'analysis.json'
    assert audit['status'] == 'passed' and audit['benchmark_job_id'] == receipt['job_id']
    assert digest(analysis) == audit['analysis_sha256']
    sealed = json.loads(analysis.read_text())
    profile = out / ('candidate-' + backend + '-fresh.pprof')
    assert digest(profile) == sealed['evidence_sha256'][profile.name]
    binary = ROOT / receipt['cache'] / 'pir-encode'
    header = command(['readelf', '-h', binary])
    # shortcut: these retained executables are non-PIE; add relocation handling before analyzing PIE binaries.
    assert re.search(r'Type:\s+EXEC', header), 'non-PIE executable required'
    build_id = re.search(r'Build ID: ([0-9a-f]+)', command(['readelf', '-n', binary]))[1]
    raw = command([GO, 'tool', 'pprof', '-symbolize=none', '-raw', profile])
    weights, pcs, mappings = parse_profile(raw)
    owner = re.findall(r'^(\d+): .* ' + re.escape(str(binary)) + r' ' + build_id + r'\s*$', mappings, re.M)
    assert len(owner) == 1, 'profile mapping path/build ID must match retained executable'
    groups, gaps = aggregate(weights, pcs, parse_symbols(command(['nm', '-S', '-n', '-C', '--defined-only', binary])), int(owner[0]))
    total = sum(weights.values())
    return dict(backend=backend, job_id=receipt['job_id'], revision=receipt['revision'],
        binary=str(binary.relative_to(ROOT)), binary_sha256=digest(binary), build_id=build_id,
        profile=str(profile.relative_to(ROOT)), profile_sha256=digest(profile),
        audit=str(audit_path.relative_to(ROOT)), audit_sha256=digest(audit_path),
        total_CPU_seconds=total / 1e9, resolved_native_leaf_CPU_seconds=sum(groups.values()) / 1e9,
        unassigned_gap_CPU_seconds=gaps / 1e9,
        unmapped_leaf_CPU_seconds=sum(ns for key, ns in weights.items() if pcs[key][1] == 0) / 1e9,
        functions=[dict(name=name, CPU_seconds=ns / 1e9, percent_all_samples=100 * ns / total)
                   for name, ns in groups.most_common()])


if __name__ == '__main__':
    result = dict(status='passed', analysis_source_sha256={name: digest(HERE / name) for name in ('run.py', 'test_profile.py')}, method='Flat unnamed leaf PCs in matching non-PIE executable only; sized nm symbols, no caller unwinding or attribution to wall phases.',
                  commands=['go tool pprof -symbolize=none -raw PROFILE', 'readelf -h/-n BINARY', 'nm -S -n -C --defined-only BINARY'],
                  cases=[analyze(backend) for backend in ('cpu', 'cuda')])
    destination = HERE / 'results.json'
    destination.write_text(json.dumps(result, indent=2) + '\n')
    for row in result['cases']:
        print(row['backend'], 'CPU seconds', row['total_CPU_seconds'], 'resolved', row['resolved_native_leaf_CPU_seconds'], 'gaps', row['unassigned_gap_CPU_seconds'])
        for item in row['functions'][:4]:
            print(round(item['percent_all_samples'], 3), item['name'])
