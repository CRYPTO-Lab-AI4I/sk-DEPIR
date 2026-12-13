#!/usr/bin/env python3
"""Independent source/plugin/payload/complete transform evidence for both codecs."""
from pathlib import Path
import json
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    receipt=json.loads((HERE/'submission.json').read_text());out=HERE/'runs'/receipt['name']
    record=json.loads((out/'results.json').read_text())
    assert record['codec_tiles']==json.loads((out/'codec-tiles.json').read_text())
    analyze=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    analyze.__globals__['HERE']=HERE
    analyze(labels=('go_codec','cpp_codec'),limitations='Fixed-order Go/C++ five-byte codecs in complete s17/s18-width CPU/hybrid forward/inverse transforms,profiled warm HPC NFS.64MiB kernels separately timed with3 alternating-order trials;no extra principal buffers/file/GPU traffic,no full-size/statistical/consumer-hardware ETA/default promotion.')
