#!/usr/bin/env python3
"""Independent source/plugin/payload/complete transform evidence for three codecs."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    analyze=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    analyze.__globals__['HERE']=HERE
    analyze(labels=('go_codec','native_both','native_decode'),limitations='Fixed-order Go/native-both/native-decode+Go-encode,one forward/inverse per CPU/hybrid s17/s18 shape,profiled warm HPC NFS. Existing kernels not repeated;no additional principal buffers/file/GPU traffic,no full-size/statistical/consumer-hardware ETA/default promotion.')
