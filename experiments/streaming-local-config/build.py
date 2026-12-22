"""Historical entry shim;implementation is tools.encoding_config.config.

No numerical/model logic lives here. Use python3 -m tools.encoding_config for
new workflows. Historical source and measurements remain in their Git revisions.
"""
import sys
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[2]))
from tools.encoding_config import config as maintained

# Preserve runpy-based experiment callers while sharing exactly one implementation.
globals().update({name:value for name,value in vars(maintained).items() if not name.startswith('__')})


from tools.encoding_config import hardware,transpose,workers
SENSITIVITY=dict(vars(transpose),main=transpose.baseline_rows)
WORKER=vars(workers)
HARDWARE=vars(hardware)

if __name__ == '__main__':maintained.main()
