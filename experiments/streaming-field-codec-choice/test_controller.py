"""Direction selection must not alter values,resources,callback work or I/O."""
import copy
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))
FIXTURE=runpy.run_path(str(ROOT/'experiments/streaming-native-field-codec/test_controller.py'))['fixture']
SUMMARY=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/analyze.py'))['summarize']


def fixture():
    rows=FIXTURE()
    for r in rows:r['codec_mode']='native' if r['native_field_codec'] else 'go'
    hybrid=copy.deepcopy(rows[2:])
    for r in hybrid:r['codec_mode']='native-decode'
    return rows+hybrid


class ControllerTests(unittest.TestCase):
    def test_exact_choice_and_accounting(self):
        rows=fixture();self.assertEqual(STUDY['verify'](rows),rows)
        rows[4]['codec_mode']='native'
        with self.assertRaises(AssertionError):STUDY['verify'](rows)
        rows=fixture();rows[5]['samples'][2]['gpu_H2D_payload_bytes']+=8
        with self.assertRaises(AssertionError):STUDY['verify'](rows)
        rows=fixture();rows[4]['storage_host_payload_bytes']+=1
        with self.assertRaises(AssertionError):STUDY['verify'](rows)

    def test_three_choice_summary_and_budget(self):
        rows=fixture()
        for r in rows[4:]:
            for sample in r['samples']:sample['total_seconds']=3
        summary=SUMMARY(rows,('go_codec','native_both','native_decode'))
        self.assertEqual(len(summary),8)
        self.assertEqual({r['comparison']for r in summary},{'native_both','native_decode'})
        self.assertTrue(all(r['native_decode_seconds']==3 and r['reduction_percent']==-50 for r in summary if r['comparison']=='native_decode'))
        # Existing two-choice summaries retain their original labels and shape.
        self.assertNotIn('comparison',SUMMARY(rows[:4],('packed','coalesced'))[0])
        b=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['cache_GiB'],b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(1,4,16,2,600,1200,1800))
        STUDY['CHECK'](STUDY['QUICK'],STUDY['ORDINARY'],STUDY['NUMERICAL'])
        self.assertIsNone(STUDY['COMMON']['workload'].__globals__['BEFORE_NUMERICAL'])
        self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'],HERE)


if __name__=='__main__':unittest.main()
