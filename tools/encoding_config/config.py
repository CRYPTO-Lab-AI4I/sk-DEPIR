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
import subprocess

from . import data
from . import hardware as hardware_model
from . import transpose as transpose_model
from . import workers as worker_model

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
READS = data.path('readers.json')
INTEGRATION = data.path('reader-integration.json')


def reader_cost(header, s, state, readers, transfer):
    """Only tile reads inherit a fraction of the matched reader speed ratio.

    Keep the original serial97103 cost exactly. Layout/write never earn noisy
    cross-case gains. Rectangular row-shuffle reads remain serial in production,
    so their cost uses the original serial sample too.
    """
    serial = json.loads(transpose_model.STRIDE.read_text())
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
    cost = transpose_model.transpose_cost(header['N'], header['K'], 2048,
                                        selected, shuffle_sample=sample)
    pairs=cost['tile_pair_equivalents']
    shuffle=6*cost['prefix_elements']/(2*2048*2048) if (cost['prefix_elements'].bit_length()-1)%2 else 0.
    cost['components_seconds']=dict(read=selected['read_seconds']*pairs+sample['read_seconds']*shuffle,
        layout=selected['layout_seconds']*pairs,write=selected['write_seconds']*pairs+sample['write_seconds']*shuffle)
    cost.update(readers=readers, reader_gain_transfer=transfer,
                read_seconds_per_pair=selected['read_seconds'],
                serial_read_seconds_per_pair=sample['read_seconds'],
                policy='Tile read gain only;layout/write and rectangular row shuffle stay serial-priced.')
    return cost


def cache_hypothesis(header, s, state, readers, reader_transfer, gain_transfer, prepare_mib, flush_mib):
    """Price read savings plus preparation/flush;all transfer assumptions stay explicit."""
    serial = json.loads(transpose_model.STRIDE.read_text())
    warm = next(r for r in serial['rows'] if r['s'] == s and r['mode'] == 'warm')
    active_values = warm['active_bytes'] / 5
    warm_read = sum(v['read_seconds'] for v in warm['samples']) / 2
    warm_write_flush = sum(v['write_seconds'] + v['flush_seconds'] for v in warm['samples']) / 2
    # Warm file service is an explicit proxy for in-RAM copy/lock/conversion,
    # cache allocation/zeroing and sequential final flush;not a measurement of them.
    prepare_rate = warm['active_bytes'] / warm_read if prepare_mib is None else prepare_mib * (1 << 20)
    flush_rate = warm['active_bytes'] / warm_write_flush if flush_mib is None else flush_mib * (1 << 20)
    costs = reader_cost(header, s, state, readers, reader_transfer)
    return dict(TileFileReadSecondsPerValue=costs['read_seconds_per_pair']/active_values,
        ShuffleFileReadSecondsPerValue=costs['serial_read_seconds_per_pair']/active_values,
        CachedReadSecondsPerValue=warm_read/active_values,
        PrepareBytesPerSecond=prepare_rate, FlushBytesPerSecond=flush_rate,
        GainTransfer=gain_transfer,
        Provenance='97103 serial warm/advised file rates and97113/97172 tile-reader evidence;explicit local serialized-cache read-only hypothesis',
        Uncertainty='Warm file read is a cached-copy/lock/conversion and allocation-rate proxy;warm write+fsync is final-flush-rate proxy. No measured cache kernel throughput,no arithmetic/write savings;not a runtime bound.')


def make_config(s, backend, ram_gib, state, revision, cuda_path='', disk_gib=0,
                input_mib=100., output_mib=100., readers='auto', reader_transfer=.5, cache_policy='auto', cache_transfer=.5,
                cache_prepare_mib=None, cache_flush_mib=None, workers=4, worker_transfer=.5):
    """Compose one explicit backend/worker portfolio and its auditable cost ledger.

    Returns (config,ledger,seed_path). No numerical/source payload is opened;
    runtime admission and fastest-priced selection remain in the Go library.
    """
    if s not in (17, 18) or backend not in ('cpu', 'cuda') or state not in ('warm', 'advised-eviction'):
        raise ValueError('explicit s17/s18,cpu/cuda and measured storage state required')
    if (not 16 <= ram_gib <= 128 or disk_gib < 0 or
            not all(math.isfinite(x) and x * (1 << 20) >= 1 for x in (input_mib, output_mib))):
        raise ValueError('RAM16..128GiB,nonnegative disk cap and positive byte/s rates required')
    if readers not in ('auto', 0, 4, 16) or not math.isfinite(reader_transfer) or not 0 <= reader_transfer <= 1:
        raise ValueError('readers auto/0/4/16 and gain transfer0..1 required')
    if cache_policy not in ('auto', 'off') or not math.isfinite(cache_transfer) or not 0 <= cache_transfer <= 1:
        raise ValueError('cache policy auto/off and gain transfer0..1 required')
    for rate in (cache_prepare_mib, cache_flush_mib):
        if rate is not None and (not math.isfinite(rate) or rate <= 0):
            raise ValueError('positive finite cache preparation/flush rates required')
    if backend == 'cuda' and not cuda_path:
        raise ValueError('GPU configuration requires an explicit trusted CUDA plugin path')
    source = transpose_model.SOURCE / f's{s}-{backend}.json'
    config = json.loads(source.read_text())
    selected = [c for c in config['Model']['Cases'] if c['Options'].get('CPUArithmetic') == 'clmul'
                and c['Options'].get('FieldCodec') == 'native'
                and c['Options'].get('VectorLayout') == 'native'
                and not c['Options'].get('ResidentScope')]
    if len(selected) != 1:
        raise ValueError('unique no-extra-cache anchor required')
    seed = selected[0]
    row = next(r for r in transpose_model.baseline_rows()['rows']
               if r['s'] == s and r['backend'] == backend and r['mode'] == state)
    worker_delta, worker_ledger = worker_model.worker_cost(
        s,backend,workers,worker_transfer,row['unchanged_nontranspose_local_seconds'])
    total = ram_gib << 30
    headroom = max(2 << 30, total // 5)
    counts = (0, 4, 16) if readers == 'auto' else (readers,)
    variants, cases, ledgers = [], [], []
    for count in counts:
        case = copy.deepcopy(seed)
        options = case['Options']
        options['HostBufferLimit'] = total - headroom - (256 << 20)
        options['CUDAPath'] = cuda_path if backend == 'cuda' else ''
        options['Workers'] = workers
        for key in ('ResidentScope', 'ResidentFormat', 'ResidentBorrow'):
            options.pop(key, None)
        for phase in ('Prefix', 'Full'):
            options[phase].pop('ResidentBytes', None)
            options[phase]['TransposeReaders'] = count
        cost = reader_cost(case['Header'], s, state, count, reader_transfer)
        case['LocalSeconds'] = row['unchanged_nontranspose_local_seconds'] + cost['seconds'] + worker_delta
        case['Provenance'] += '; local transpose97103;reader probe97113/integration97172;tile-read-only gain;worker97677'
        case['Uncertainty'] = (
            'Projection only:nontranspose costs remain historical NFS anchors;local full-domain '
            'tile/prefix/shuffle transfer unmeasured;no measured local cache curve '
            'or consumer calibration. Eviction advice is not a cold-device guarantee. '
            f'Reader tile-read transfer={reader_transfer:g};write/layout/shuffle unchanged.'
            + (' Worker response uses existing clmul callback floors and residual Taylor,not complete speed ratios;'
               f' worker-transfer={worker_transfer:g},prefix/cache/host transfer unmeasured.' if backend == 'cpu'
               else ' GPU keeps four host workers;no worker benefit is credited.'))
        cache = cache_hypothesis(case['Header'], s, state, count, reader_transfer, cache_transfer,
                                 cache_prepare_mib, cache_flush_mib)
        if cache_policy == 'auto':
            case['SerializedCache'] = cache
            case['Provenance'] += '; ' + cache['Provenance']
            case['Uncertainty'] += '; ' + cache['Uncertainty']
        variants.append(copy.deepcopy(options))
        cases.append(case)
        ledgers.append(cost)
        if cache_policy == 'auto':
            cached = copy.deepcopy(options)
            cached['ResidentScope'], cached['ResidentFormat'] = 'pipeline', 'serialized'
            cached['Full']['ResidentBytes'] = (2*s + 7)//8
            variants.append(cached)

    environment = (f'projected-HPC-local-xfs-s{s}-{state};worker97677-transfer={worker_transfer:g};cache-policy={cache_policy};'
                   f'reader-transfer={reader_transfer:g};cache-transfer={cache_transfer:g};'
                   f'prepare={cache["PrepareBytesPerSecond"]!r};flush={cache["FlushBytesPerSecond"]!r}')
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
    return config, dict(row, reader_ledgers=ledgers,worker_ledger=worker_ledger), source


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--revision',help='Pinned source revision for exported configs;default current Git HEAD')
    p.add_argument('--s', type=int, choices=(17, 18), required=True)
    p.add_argument('--ram-gib', type=int, required=True)
    p.add_argument('--backend', choices=('cpu', 'cuda', 'both'), default='cpu')
    p.add_argument('--hardware-profile',type=Path,help='Complete target pir-calibrate profile;requires matching HPC reference')
    p.add_argument('--reference-profile',type=Path,help='Complete matching source-HPC pir-calibrate profile')
    p.add_argument('--hardware-gain-transfer',type=float,default=.5,help='Component hardware scaling transfer0..1;not a bound')
    p.add_argument('--cpu-workers', type=int, default=4,
                   help='Admitted CPU-worker maximum;auto policy offers known counts up to this cap')
    p.add_argument('--worker-policy', choices=('auto','fixed'), default='auto',
                   help='Auto retains smaller CPU counts;fixed pins a count;GPU uses its profile host count or4')
    p.add_argument('--worker-gain-transfer', type=float, default=.5,
                   help='Explicit worker-phase response transfer0..1;zero preserves four-worker prices')
    p.add_argument('--storage-state', choices=('warm', 'advised-eviction'), default='advised-eviction')
    p.add_argument('--disk-gib', type=int, default=0, help='Combined private work/output cap;0 unconstrained')
    p.add_argument('--cuda-path', default='', help='Explicit trusted plugin path;required when offering GPU')
    p.add_argument('--transpose-readers', choices=('auto', '0', '4', '16'), default='auto',
                   help='Offer serial/4/16 to projection selector,or pin a count;library defaults stay serial')
    p.add_argument('--reader-gain-transfer', type=float, default=.5, help='Explicit tile-read gain hypothesis0..1')
    p.add_argument('--cache-policy', choices=('auto', 'off'), default='auto',
                   help='Offer serialized pipeline cache as well as no-cache;off retains earlier policy')
    p.add_argument('--cache-gain-transfer', type=float, default=.5,
                   help='Explicit cached transpose-read gain hypothesis0..1;preparation/flush always charged')
    p.add_argument('--cache-prepare-mib-per-second', type=float,
                   help='Override assumed allocation/zeroing rate;default warm-file read proxy')
    p.add_argument('--cache-flush-mib-per-second', type=float,
                   help='Override assumed final flush rate;default warm-file write+fsync proxy')
    p.add_argument('--input-mib-per-second', type=float, default=100.)
    p.add_argument('--output-mib-per-second', type=float, default=100.)
    p.add_argument('--output', type=Path, required=True, help='Fresh directory for trusted range configs')
    a = p.parse_args(argv)
    data.verify_bundle()
    revision = a.revision or subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=ROOT, text=True).strip()
    if len(revision)!=40 or any(c not in '0123456789abcdef' for c in revision):p.error('full source commit hash required')
    backends = ('cpu', 'cuda') if a.backend == 'both' else (a.backend,)
    readers = 'auto' if a.transpose_readers == 'auto' else int(a.transpose_readers)
    if bool(a.hardware_profile)!=bool(a.reference_profile):
        p.error('target and reference profiles must be supplied together')
    if not 1<=a.cpu_workers<=16:p.error('CPU worker maximum1..16 required')
    profile=hardware_model.Profile(a.hardware_profile) if a.hardware_profile else None
    reference=hardware_model.Profile(a.reference_profile) if profile else None
    if not profile and a.cpu_workers not in (4,8,16):p.error('without profiles,CPU choices remain4/8/16')
    cpu_counts = [w for w in (4,8,16) if w <= a.cpu_workers] if a.worker_policy == 'auto' else [a.cpu_workers]
    if profile:
        cpu_counts=hardware_model.choices(profile,a.s,a.cpu_workers,a.worker_policy)
    prepared=[]
    for backend in backends:
        counts=cpu_counts if backend=='cpu' else [profile.data['GPUHostWorkers'] if profile else 4]
        for workers in counts:
            if workers>a.cpu_workers:raise ValueError('GPU host workers exceed CPU admission')
            config,row,source=make_config(a.s,backend,min(128,max(16,a.ram_gib)) if profile else a.ram_gib,
                a.storage_state,revision,a.cuda_path,a.disk_gib,a.input_mib_per_second,a.output_mib_per_second,
                0 if profile and workers<4 and readers=='auto' else readers,a.reader_gain_transfer,a.cache_policy,a.cache_gain_transfer,
                a.cache_prepare_mib_per_second,a.cache_flush_mib_per_second,4 if profile else workers,a.worker_gain_transfer)
            if profile:
                config,row['hardware_ledger']=hardware_model.rebase(config,row,reference,profile,a.s,backend,
                    workers,a.ram_gib,a.storage_state,a.hardware_gain_transfer)
            prepared.append((config,row,source))
    a.output.mkdir(parents=True, exist_ok=False)
    manifest = dict(scope='Explicit local transpose-only projections,not fastest arbitrary-hardware calibration.',
                    revision=revision, environment=prepared[0][0]['Environment'], configurations=[], sources={},
                    limitations=['HPC4-worker phase anchors with conditional97677 responses up to16 CPU workers;GPU retains4 host workers/one H200.',
                                 'Serialized cache prices only explicit transpose-read savings plus preparation/flush;other benefits unknown.',
                                 'Serial remains offered;only tile reads get partial concurrency credit.',
                                 'Streamed final output retains internal random-access private work files.'])
    # The bundle carries byte-identical frozen inputs and explicit historical
    # provenance. Runtime generation never reads experiment trees or Go tests.
    for config, row, source in prepared:
        backend = config['Variants'][0]['Backend']
        workers = config['Variants'][0]['Workers']
        suffix = '' if workers == 4 else f'-w{workers}'
        name = f's{a.s}-{backend}{suffix}.json'
        (a.output / name).write_text(json.dumps(config, indent=2) + '\n')
        manifest['configurations'].append(dict(path=name, backend=backend, workers=workers,worker_ledger=row['worker_ledger'],hardware_ledger=row.get('hardware_ledger'),
            choices=[dict(readers=c['Options']['Full']['TransposeReaders'], local_seconds=c['LocalSeconds'],
                          transpose_ledger=ledger, cache_hypothesis=c.get('SerializedCache')) for c, ledger in zip(config['Model']['Cases'], row['reader_ledgers'])]))
    if profile:
        manifest['scope']='Explicit portable component normalization;not a measured whole-client cost or optimality guarantee.'
        manifest['profiles']={k:dict(path=str(v.path),sha256=v.digest,label=v.data['Label'],revision=v.data['Revision']) for k,v in (('reference',reference),('target',profile))}
        manifest['limitations']+=['Worker interpolation within measured range only;CPU1..16 and RAM4..1024GiB supported with profiles;no capacity extrapolation of numerical timings.','Residual split and kernel-to-phase transfer are assumptions;small-file advised reads are not cold-device measurements.']
    manifest['sources'] = data.source_hashes()
    manifest['calibration_bundle'] = dict(version=1,path='tools/encoding_config/data/hpc',
        manifest_sha256=hashlib.sha256((data.DIRECTORY/'manifest.json').read_bytes()).hexdigest())
    for module in (data,hardware_model,transpose_model,worker_model):
        path=Path(module.__file__)
        manifest['sources']['tools/encoding_config/'+path.name]=hashlib.sha256(path.read_bytes()).hexdigest()
    manifest['sources']['tools/encoding_config/config.py']=hashlib.sha256(Path(__file__).read_bytes()).hexdigest()
    (a.output / 'manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    print(json.dumps(dict(output=str(a.output), environment=manifest['environment'],
                         configurations=[r['path'] for r in manifest['configurations']]), indent=2))


if __name__ == '__main__':
    main()
