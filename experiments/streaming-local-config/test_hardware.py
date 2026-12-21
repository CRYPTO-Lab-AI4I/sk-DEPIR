"""Deterministic model checks;synthetic rates are never published as measurements."""
import copy
import json
from pathlib import Path
import runpy
import tempfile
import unittest

HERE=Path(__file__).resolve().parent
BUILD=runpy.run_path(str(HERE/'build.py'))
HW=BUILD['HARDWARE']


def fixture():
    p=dict(Version=1,Signature='liftrs-hardware-v1',Complete=True,CPUArithmetic='clmul',
           Label='synthetic unit fixture',Revision='test-only',Vectors=16,IOBytes=16<<20,Repeats=3,
           GPUHostWorkers=4,DeviceBudgetBytes=512<<20,Points=[])
    for s in (17,18):
        for b in ('cpu','cuda'):
            for w in ((1,4,16) if b=='cpu' else (4,)):
                for kind in HW['KINDS']:
                    value=(1+1/w)*1e-6
                    p['Points'].append(dict(Kind=kind,Backend=b,Location='',S=s,Workers=w,
                        Units=(1<<s)*16,SecondsPerUnit=value,Samples=[value]*3,Digest='a'*64))
    for kind in ('memory-copy','disk-write-sync','disk-read-warm','disk-read-advised','disk-stride-warm','disk-stride-advised'):
        for location in (('',) if kind=='memory-copy' else ('workspace','residual')):
            p['Points'].append(dict(Kind=kind,Backend='host',Location=location,S=0,Workers=1,
                Units=16<<20,SecondsPerUnit=1e-7,Samples=[1e-7]*3))
    return p


class HardwareTests(unittest.TestCase):
    def setUp(self):
        self.temp=tempfile.TemporaryDirectory();self.addCleanup(self.temp.cleanup)
        self.path=Path(self.temp.name)

    def load(self,data,name='profile'):
        path=self.path/(name+'.json');path.write_text(json.dumps(data));return HW['Profile'](path)

    def test_interpolation_coverage(self):
        p=self.load(fixture())
        self.assertAlmostEqual(p.point('rows','cpu',s=18,workers=6),(1+1/6)*1e-6)
        self.assertEqual(HW['choices'](p,18,6,'auto'),[1,2,4,6])
        for w in (0,17):
            with self.assertRaises(ValueError):p.point('rows','cpu',s=18,workers=w)
        with self.assertRaises(ValueError):p.point('rows','cuda',s=18,workers=2)

    def test_identity_both_backends(self):
        p=self.load(fixture())
        for s in (17,18):
            for backend in ('cpu','cuda'):
                c,row,_=BUILD['make_config'](s,backend,32,'warm','unit-test','/trusted/plugin')
                out,ledger=HW['rebase'](c,row,p,p,s,backend,4,32,'warm')
                self.assertEqual(out['Budget'],c['Budget'])
                self.assertEqual(out['Variants'],c['Variants'])
                for old,new in zip(c['Model']['Cases'],out['Model']['Cases']):
                    self.assertAlmostEqual(old['LocalSeconds'],new['LocalSeconds'])
                    for key in ('TileFileReadSecondsPerValue','ShuffleFileReadSecondsPerValue','CachedReadSecondsPerValue','PrepareBytesPerSecond','FlushBytesPerSecond'):
                        self.assertEqual(old['SerializedCache'][key],new['SerializedCache'][key])
                self.assertEqual(len(ledger['components']),3)

    def test_component_isolation_and_ram(self):
        source=fixture();target=copy.deepcopy(source)
        for point in target['Points']:
            if point['Backend']=='cuda':
                point['SecondsPerUnit']*=.5;point['Samples']=[point['SecondsPerUnit']]*3
        a=self.load(source,'source');b=self.load(target,'target')
        for backend in ('cpu','cuda'):
            c,row,_=BUILD['make_config'](18,backend,16,'advised-eviction','unit-test','/trusted/plugin')
            out,_=HW['rebase'](c,row,a,b,18,backend,4,8,'advised-eviction')
            self.assertEqual(out['Budget']['Memory']['TotalBytes'],8<<30)
            for old,new in zip(c['Model']['Cases'],out['Model']['Cases']):
                if backend=='cpu':self.assertAlmostEqual(old['LocalSeconds'],new['LocalSeconds'])
                else:self.assertLess(new['LocalSeconds'],old['LocalSeconds'])
                self.assertEqual(old['Code'],new['Code'])
                self.assertEqual(old['Message'],new['Message'])
                self.assertEqual(old['Upload'],new['Upload'])

    def test_reject_incomplete_shape_and_proofs(self):
        p=fixture();p['Complete']=False
        with self.assertRaises(ValueError):self.load(p)
        a=self.load(fixture(),'a');p=fixture();p['Vectors']=8
        for point in p['Points']:
            if point['Backend']!='host':point['Units']//=2
        b=self.load(p,'b')
        with self.assertRaises(ValueError):HW['compatible'](a,b,18,'cpu',4)
        p=fixture();p['Points'][0]['Digest']='b'*64;b=self.load(p,'c')
        with self.assertRaises(ValueError):HW['compatible'](a,b,17,'cpu',4)
        p=fixture();p['Points'][0]['Samples'][0]=float('nan')
        with self.assertRaises(ValueError):self.load(p)


if __name__=='__main__':unittest.main()
