"""Compatibility entry;maintained tests live outside experiments."""
import sys
from pathlib import Path
import unittest
sys.path.insert(0,str(Path(__file__).resolve().parents[2]))
from tools.encoding_config.tests.test_config import LocalConfigTests

if __name__ == '__main__':unittest.main()
