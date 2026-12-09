import json
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent

class RunnerTests(unittest.TestCase):
    def test_inherited_cpu_preset_admits_the_gpu_subset(self):
        study=runpy.run_path(str(HERE/'run.py'))
        budget=study['CLI']['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'],budget['cpus'],budget['host_GiB']),(1,4,16))
        cases=study['CLI']['case_schedule']()
        self.assertEqual(len(cases),4)
        self.assertEqual({b for _,b,_ in cases},{'cpu','cuda'})
        self.assertEqual(len({label for _,_,label in cases}),4)
        self.assertEqual({s['field_packing']for s,_,_ in cases},{'native'})
        self.assertEqual({(s['tag_bytes'],s['bucket_bytes'])for s,_,_ in cases},{(65536,32768),(4<<20,131072)})

if __name__=='__main__':unittest.main()
