"""Historical entry shim;implementation is tools.encoding_config.hardware.

No numerical/model logic lives here. Use python3 -m tools.encoding_config for
new workflows. Historical source and measurements remain in their Git revisions.
"""
import sys
from pathlib import Path
sys.path.insert(0,str(Path(__file__).resolve().parents[2]))
from tools.encoding_config import hardware as maintained

# Preserve runpy-based experiment callers while sharing exactly one implementation.
globals().update({name:value for name,value in vars(maintained).items() if not name.startswith('__')})
