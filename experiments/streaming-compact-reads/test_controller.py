"""Reject incorrect four-way evidence, changed transfers and missing staging."""
import copy
from pathlib import Path
import runpy
import unittest
from unittest.mock import patch

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))
FIXTURE=runpy.run_path(str(ROOT/'experiments/streaming-gpu-blocks/test_controller.py'))['fixture']


def fixture():
    rows=FIXTURE()[4:]
    for r in rows:
        r.update(taylor_read_mode='packed',taylor_scratch_bytes=0)
        for a in r['samples']:
            if r['field_storage_bits']:a.update(read_bytes=625,write_bytes=625)
    merged=copy.deepcopy(rows)
    for r in merged:
        r.update(taylor_read_mode='coalesced',taylor_scratch_bytes=8<<20,
                 storage_host_payload_bytes=r['storage_host_payload_bytes']+(8<<20))
        for a in r['samples']:a.update(read_calls=3,read_bytes=a['read_bytes']//2)
    return rows+merged


class ControllerTests(unittest.TestCase):
    def test_exact_four_way_checks(self):
        self.assertEqual(STUDY['verify'](fixture()),fixture())
        for mutate in [lambda r:r.pop(),lambda r:r[1]['samples'][2].update(gpu_H2D_payload_bytes=0),
                       lambda r:r[1]['samples'][0].update(output_sha256='wrong'),
                       lambda r:r[2].update(taylor_scratch_bytes=0),
                       lambda r:r[3]['samples'][0].update(read_bytes=99999),
                       lambda r:r[1]['samples'][0].update(write_bytes=1000),
                       lambda r:r[2]['samples'][0]['callbacks']['windows'].update(words=1)]:
            bad=fixture();mutate(bad)
            with self.assertRaises(AssertionError):STUDY['verify'](bad)

    def test_budget_selector_and_adapter(self):
        b=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB'],b['scratch_GiB']),(1,4,16,12,2,4))
        self.assertEqual((b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(600,1200,1800))
        STUDY['CHECK'](STUDY['QUICK'],STUDY['ORDINARY'],STUDY['NUMERICAL'])
        self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'],HERE)
        record={};env={}
        with patch.dict(STUDY['PREVIOUS'],workload=lambda *args:None):
            STUDY['workload'](None,None,None,None,record,env,None)
        self.assertIn('scope',record);self.assertEqual(env,{})


if __name__=='__main__':unittest.main()
