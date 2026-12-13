#!/usr/bin/env python3
"""Independent source/plugin/payload/oracle checks with exact overlap labels."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
if __name__=='__main__':
    analyze=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['analyze']
    analyze.__globals__['HERE']=HERE
    analyze(labels=('synchronous','read_ahead'),limitations='Fixed-order synchronous versus read-ahead vector rows,profiled warm HPC NFS,one forward/inverse per CPU/hybrid shape. Extra host8/16MiB,unchanged GPU/file work;no full-size/statistical/consumer-hardware ETA or default promotion.')
