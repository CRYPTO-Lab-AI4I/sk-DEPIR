"""Timing composition, explicit resident mapping and launcher selection controls."""
import copy
from pathlib import Path
import re
import runpy
import unittest

HERE=Path(__file__).resolve().parent
S=runpy.run_path(str(HERE/'run.py'))


class ControllerTests(unittest.TestCase):
    def test_components_and_model(self):
        rows=[]
        for name,retained in [('baseline',0),('full',100),('half',50)]:
            for backend in ('cpu','cuda'):
                fresh=dict(plan=dict(Header={},Options=dict(Backend=backend,Prefix=dict(ResidentBytes=retained),Full=dict(ResidentBytes=retained))),result=dict(TotalSeconds=30,Encoding=dict(Coefficients=dict(Transforms=[dict(Phase=p,Seconds=j+1)for j,p in enumerate(S['PHASES'])]))))
                rows.append(dict(label=name+'-'+backend,backend=backend,fresh=fresh,reuse=copy.deepcopy(fresh)))
        S['verify_components'](rows)
        m=S['make_model'](rows,'test-revision')
        self.assertEqual(m['Boundary'],'api-total')
        for c in m['Cases']:
            self.assertEqual(c['FixedSeconds'],15)
            self.assertEqual(c['Prefix'][0]['ForwardSeconds'],1.5)
        rows[0]['fresh']['result']['Encoding']['Coefficients']['Transforms'].pop()
        with self.assertRaises(AssertionError):S['verify_components'](rows)

    def test_mapping_and_budget(self):
        self.assertFalse(re.search(S['CONFIG']['fixture_checks'],'TestStreamingRuntimeMeasuredAnchors'))
        self.assertEqual(len(S['CLI']['case_schedule']()),6)
        for schedule,backend,label in S['CLI']['case_schedule']():
            o=S['CLI']['client_options'](schedule,backend,Path('/trusted/library.so'))
            self.assertEqual(o['Prefix'].get('ResidentBytes',0),schedule['prefix_resident_bytes'])
            self.assertEqual(o['Full'].get('ResidentBytes',0),schedule['resident_bytes'])
        b=S['CLI']['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))


if __name__=='__main__':unittest.main()
