#!/usr/bin/env python3
"""Verify larger-width calibration and compare both CPU/GPU curves."""
from pathlib import Path
import runpy

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]

if __name__ == '__main__':
    analyze = runpy.run_path(str(ROOT / 'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    analyze.__globals__['HERE'] = HERE
    # Shared summary groups equal-shape rows; the fixture saves each shape's
    # four capacities together, so reorder only the summary, never raw evidence.
    summarize = analyze.__globals__['summarize']

    def summarize_widths(rows, labels):
        return summarize([rows[0], rows[4], rows[1], rows[5], rows[2], rows[6], rows[3], rows[7]], labels)

    analyze.__globals__['summarize'] = summarize_widths
    analyze(labels=('file', 'quarter', 'half', 'all'), limitations=(
        'Fixed-order profiled warm HPC NFS dimension24/s16/s18-field CPU/GPU '
        'component curves. Complete includes preload/flush. One forward/inverse '
        'per point;not full encoding,statistical bound,consumer storage,RSS '
        'guarantee or automatic fastest selection.'
    ))
