"""Ensure bounded probes, checkpoint reuse and explicit backend selection."""
import copy
import json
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
        self.assertEqual(g['RANGE_TEST'],'TestStreamingHTTPClientIntegration')
        self.assertEqual(g['RANGE_CASE_FILE'],'http-cases.json')
        self.assertEqual(g['RANGE_SECONDS']+120+120,600)
        for name in ('TestStreamingHTTPTransportProfile','TestStreamingHTTPClientIntegration'):
            self.assertFalse(re.search(g['QUICK'],name));self.assertFalse(re.search(g['RACE'],name))
    def test_HTTP_backend_flags(self):
        data=json.loads((HERE.parents[1]/'experiments/streaming-range-client/runs/ranges-02/results.json').read_text())
        rows=copy.deepcopy(data['range_cases'])
        for r in rows:r['http_inputs']=True
        S['verify_ranges'](rows,data['cases'])
        rows[0]['http_inputs']=False
        with self.assertRaises(AssertionError):S['verify_ranges'](rows,data['cases'])

    def test_transport_accounting(self):
        rows=[]
        for chunk in (64<<10,1<<20,4<<20):
            for delay in (0,1000):
                n=64<<20
                rows.append(dict(chunk_bytes=chunk,delay_per_request_microseconds=delay,bytes=n,seconds=1,manifest_generation_seconds=1,HTTP_requests=n//chunk,source=dict(FetchCalls=n//chunk,FetchedBytes=n,ResidentBytes=chunk+32*(n//chunk)),MiB_per_second=64,SHA256='0'*64))
        S['verify_transport'](rows)
        rows=copy.deepcopy(rows);rows[-1]['source']['ResidentBytes']+=1
        with self.assertRaises(AssertionError):S['verify_transport'](rows)
if __name__=='__main__':unittest.main()
