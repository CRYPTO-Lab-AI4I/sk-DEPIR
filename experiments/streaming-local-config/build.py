#!/usr/bin/env python3
"""Export explicit local-storage projection configs for the shared range client.

Reuse full-anchor options and transpose-only phase estimates. Reader choices have
paired CPU/GPU evidence, not full-size calibration. No numerical execution or
hardware detection; incompatible storage assumptions never compete as algorithms.
"""
import argparse
import copy
import hashlib
import json
import math
from pathlib import Path
import runpy
import subprocess

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
SENSITIVITY = runpy.run_path(str(ROOT / 'experiments/streaming-local-reads/sensitivity.py'))
READS = ROOT / 'experiments/streaming-local-reads/runs/reads-01/analysis.json'
INTEGRATION = ROOT / 'experiments/streaming-transpose-readers/runs/readers-01/analysis.json'


def reader_cost(header, s, state, readers, transfer):
    """Only tile reads inherit a fraction of the matched reader speed ratio.

    Keep the original serial97103 cost exactly. Layout/write never earn noisy
    cross-case gains. Rectangular row-shuffle reads remain serial in production,
    so their cost uses the original serial sample too.
    """
    serial = json.loads(SENSITIVITY['STRIDE'].read_text())
    row = next(r for r in serial['rows'] if r['s'] == s and r['mode'] == state)
    sample = {k: sum(v[k] for v in row['samples']) / 2
              for k in ('read_seconds', 'layout_seconds', 'write_seconds')}
    selected = dict(sample)
    if readers:
        evidence = json.loads(READS.read_text())
        integration = json.loads(INTEGRATION.read_text())
        if evidence['status'] != 'verified' or integration['status'] != 'verified':
            raise ValueError('verified reader probe and paired integration are required')
        matched = [r for r in evidence['rows'] if r['s'] == s and r['mode'] == state]
        serial_row = next(r for r in matched if r['readers'] == 1)
        candidate = next(r for r in matched if r['readers'] == readers)
        ratio = (sum(v['read_seconds'] for v in candidate['samples']) /
                 sum(v['read_seconds'] for v in serial_row['samples']))
        selected['read_seconds'] *= 1 + transfer * (ratio - 1)
    cost = SENSITIVITY['transpose_cost'](header['N'], header['K'], 2048,
                                        selected, shuffle_sample=sample)
    cost.update(readers=readers, reader_gain_transfer=transfer,
                read_seconds_per_pair=selected['read_seconds'],
                serial_read_seconds_per_pair=sample['read_seconds'],
                policy='Tile read gain only;layout/write and rectangular row shuffle stay serial-priced.')
    return cost


def make_config(s, backend, ram_gib, state, revision, cuda_path='', disk_gib=0,
                input_mib=100., output_mib=100., readers='auto', reader_transfer=.5):
    if s not in (17, 18) or backend not in ('cpu', 'cuda') or state not in ('warm', 'advised-eviction'):
        raise ValueError('explicit s17/s18,cpu/cuda and measured storage state required')
    if (not 16 <= ram_gib <= 128 or disk_gib < 0 or
            not all(math.isfinite(x) and x * (1 << 20) >= 1 for x in (input_mib, output_mib))):
        raise ValueError('RAM16..128GiB,nonnegative disk cap and positive byte/s rates required')
    if readers not in ('auto', 0, 4, 16) or not math.isfinite(reader_transfer) or not 0 <= reader_transfer <= 1:
        raise ValueError('readers auto/0/4/16 and gain transfer0..1 required')
    if backend == 'cuda' and not cuda_path:
        raise ValueError('GPU configuration requires an explicit trusted CUDA plugin path')
    source = SENSITIVITY['SOURCE'] / f'projection-s{s}-{backend}-compact-16GiB.json'
    config = json.loads(source.read_text())
    selected = [c for c in config['Model']['Cases'] if c['Options'].get('CPUArithmetic') == 'clmul'
                and c['Options'].get('FieldCodec') == 'native'
                and c['Options'].get('VectorLayout') == 'native'
                and not c['Options'].get('ResidentScope')]
    if len(selected) != 1:
        raise ValueError('unique no-extra-cache anchor required')
    seed = selected[0]
    row = next(r for r in SENSITIVITY['main']()['rows']
               if r['s'] == s and r['backend'] == backend and r['mode'] == state)
    total = ram_gib << 30
    headroom = max(2 << 30, total // 5)
    counts = (0, 4, 16) if readers == 'auto' else (readers,)
    variants, cases, ledgers = [], [], []
    for count in counts:
        case = copy.deepcopy(seed)
        options = case['Options']
        options['HostBufferLimit'] = total - headroom - (256 << 20)
        options['CUDAPath'] = cuda_path if backend == 'cuda' else ''
        for key in ('ResidentScope', 'ResidentFormat', 'ResidentBorrow'):
            options.pop(key, None)
        for phase in ('Prefix', 'Full'):
            options[phase].pop('ResidentBytes', None)
            options[phase]['TransposeReaders'] = count
        cost = reader_cost(case['Header'], s, state, count, reader_transfer)
        case['LocalSeconds'] = row['unchanged_nontranspose_local_seconds'] + cost['seconds']
        case['Provenance'] += '; local transpose97103;reader probe97113/integration97172;tile-read-only gain'
        case['Uncertainty'] = (
            'Projection only:nontranspose costs remain historical NFS anchors;local full-domain '
            'tile/prefix/shuffle transfer unmeasured;no-extra-cache policy,no local cache curve '
            'or consumer calibration. Eviction advice is not a cold-device guarantee. '
            f'Reader tile-read transfer={reader_transfer:g};write/layout/shuffle unchanged.')
        variants.append(copy.deepcopy(options))
        cases.append(case)
        ledgers.append(cost)
    environment = (f'projected-HPC-four-workers-local-xfs-s{s}-{state};no-extra-cache;'
                   f'reader-transfer={reader_transfer:g}')
    model = config['Model']
    model.update(Environment=environment, Cases=cases)
    for name in ('Code', 'Message'):
        model[name]['BytesPerSecond'] = int(input_mib * (1 << 20))
    model['Upload']['BytesPerSecond'] = int(output_mib * (1 << 20))
    model['Provenance'] = f'Caller-assumed input{input_mib:g}MiB/s,output{output_mib:g}MiB/s;5ms fetch,50ms commit;no overlap'
    model['Uncertainty'] = 'Assumed transport;not measured provider/network;historical warm source service may remain inside anchor.'
    config.update(Environment=environment, Revision=revision, Variants=variants,
                  Budget=dict(Memory=dict(TotalBytes=total, HeadroomBytes=headroom),
                              TransportBytes=256 << 20, LocalFileBytes=disk_gib << 30), Model=model)
    return config, dict(row, reader_ledgers=ledgers), source


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--s', type=int, choices=(17, 18), required=True)
    p.add_argument('--ram-gib', type=int, required=True)
    p.add_argument('--backend', choices=('cpu', 'cuda', 'both'), default='cpu')
    p.add_argument('--storage-state', choices=('warm', 'advised-eviction'), default='advised-eviction')
    p.add_argument('--disk-gib', type=int, default=0, help='Combined private work/output cap;0 unconstrained')
    p.add_argument('--cuda-path', default='', help='Explicit trusted plugin path;required when offering GPU')
    p.add_argument('--transpose-readers', choices=('auto', '0', '4', '16'), default='auto',
                   help='Offer serial/4/16 to projection selector,or pin a count;library defaults stay serial')
    p.add_argument('--reader-gain-transfer', type=float, default=.5, help='Explicit tile-read gain hypothesis0..1')
    p.add_argument('--input-mib-per-second', type=float, default=100.)
    p.add_argument('--output-mib-per-second', type=float, default=100.)
    p.add_argument('--output', type=Path, required=True, help='Fresh directory for trusted range configs')
    a = p.parse_args()
    revision = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip()
    backends = ('cpu', 'cuda') if a.backend == 'both' else (a.backend,)
    readers = 'auto' if a.transpose_readers == 'auto' else int(a.transpose_readers)
    prepared = [make_config(a.s, b, a.ram_gib, a.storage_state, revision, a.cuda_path, a.disk_gib,
                            a.input_mib_per_second, a.output_mib_per_second, readers, a.reader_gain_transfer)
                for b in backends]
    a.output.mkdir(parents=True, exist_ok=False)
    manifest = dict(scope='Explicit local transpose-only projections,not fastest arbitrary-hardware calibration.',
                    revision=revision, environment=prepared[0][0]['Environment'], configurations=[], sources={},
                    limitations=['Reference4 HPC CPU workers/one H200,not consumer hardware.',
                                 'No extra application cache;more RAM does not invent local cache speedup.',
                                 'Serial remains offered;only tile reads get partial concurrency credit.',
                                 'Streamed final output retains internal random-access private work files.'])
    evidence = [SENSITIVITY['STRIDE'], Path(__file__), ROOT / 'experiments/streaming-local-reads/sensitivity.py']
    if readers != 0:
        evidence += [READS, INTEGRATION]
    for config, row, source in prepared:
        backend = config['Variants'][0]['Backend']
        name = f's{a.s}-{backend}.json'
        (a.output / name).write_text(json.dumps(config, indent=2) + '\n')
        manifest['configurations'].append(dict(path=name, backend=backend,
            choices=[dict(readers=c['Options']['Full']['TransposeReaders'], local_seconds=c['LocalSeconds'],
                          transpose_ledger=ledger) for c, ledger in zip(config['Model']['Cases'], row['reader_ledgers'])]))
        evidence.append(source)
    for source in evidence:
        manifest['sources'][str(source.relative_to(ROOT))] = hashlib.sha256(source.read_bytes()).hexdigest()
    (a.output / 'manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    print(json.dumps(dict(output=str(a.output), environment=manifest['environment'],
                         configurations=[r['path'] for r in manifest['configurations']]), indent=2))


if __name__ == '__main__':
    main()
