#!/usr/bin/env python3
"""Run frozen forecast code against separately retained, verified evidence."""
import argparse
from pathlib import Path
import runpy
import sys


def main():
    p = argparse.ArgumentParser(description=__doc__)
    for name in ('source', 'data', 'output', 'revision', 'cohort'):
        p.add_argument('--' + name, required=True)
    p.add_argument('--codec', choices=('go', 'native', 'native-decode'), required=True)
    p.add_argument('--transfer', type=float, default=.5)
    p.add_argument('--native-phase-share', type=float, default=.5)
    p.add_argument('--layout', choices=('scalar','native'), default='scalar')
    p.add_argument('--layout-transfer', type=float, default=.5)
    p.add_argument('--cache-composition', choices=('legacy','residual-native'), default='legacy')
    p.add_argument('--ram-gib', type=int, nargs='+', default=[16, 24, 32, 48, 64])
    a = p.parse_args()
    source, data = Path(a.source), Path(a.data)
    sys.path.insert(0, str(source / 'experiments/streaming-complete-forecast'))
    script = runpy.run_path(str(source / 'experiments/streaming-complete-forecast/run.py'))
    script['main'].__globals__.update(
        ROOT=data, SOURCE=source, SOURCE_REVISION=a.revision, HERE=Path(a.output),
        S18_CODE=data / '.cache/liftrs/distributed-s18-full-preprocessing/full-03/s18/s18-code.bin')
    sys.argv = ['forecast', a.cohort, '--field-codec', a.codec,
                '--codec-gain-transfer', str(a.transfer), '--native-phase-share', str(a.native_phase_share),
                '--vector-layout', a.layout, '--layout-gain-transfer', str(a.layout_transfer),
                '--cache-composition', a.cache_composition, '--allow-projection-configs',
                '--ram-gib', *map(str, a.ram_gib)]
    script['main']()


if __name__ == '__main__':
    main()
