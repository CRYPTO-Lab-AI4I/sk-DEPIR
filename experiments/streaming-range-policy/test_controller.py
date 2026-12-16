"""Check bounded admission and exclusion of opt-in execution tests."""
import hashlib
from pathlib import Path
import re
import runpy
import unittest
HERE=Path(__file__).resolve().parent
S=runpy.run_path(str(HERE/'run.py'))
class ControllerTests(unittest.TestCase):
    def test_budget_and_selectors(self):
        b=S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))
        g=S['PREVIOUS']['workload'].__globals__
        self.assertEqual(g['RANGE_TEST'],'TestStreamingRangeBudgetIntegration')
        for name in ('TestStreamingRangeBudgetIntegration','TestStreamingRangeClientIntegration','TestStreamingHTTPClientIntegration'):
            self.assertFalse(re.search(g['QUICK'],name));self.assertFalse(re.search(g['RACE'],name))
        self.assertLessEqual(g['RANGE_SECONDS']+120,600)
    def test_frozen_suite_excludes_historical_payloads(self):
        g=S['PREVIOUS']['workload'].__globals__
        for name in ('TestStreamingRuntimeSavedSelection','TestStreamingRuntimeHistoricalAnchors','TestStreamingRuntimeMeasuredAnchors','TestStreamingMemoryClientSchedules','TestStreamingMemoryWidthProfile','TestStreamingMemoryVectorProfile'):
            self.assertFalse(re.search(g['QUICK'],name),name)
            self.assertFalse(re.search(g['RACE'],name),name)
        for name in ('TestStreamingRangeMemoryRanking','TestStreamingRangePolicyErrors','TestStreamingPipelineNativeMemoryExtent','TestStreamingRuntimeExactAnchor','TestStreamingMemoryRetentionPlans'):
            self.assertTrue(re.search(g['QUICK'],name),name)

    def test_anchor_seal(self):
        self.assertEqual(hashlib.sha256(S['ANCHORS'].read_bytes()).hexdigest(),S['ANCHOR_SHA'])
if __name__=='__main__':unittest.main()
