"""Focused checks of config adaptation,not another runtime measurement suite."""
from pathlib import Path
import runpy
import unittest

BUILD=runpy.run_path(str(Path(__file__).with_name('build.py')))['make_config']


class LocalConfigTests(unittest.TestCase):
    def test_exact_policies_and_independent_scenarios(self):
        cpu,row,_=BUILD(18,'cpu',32,'advised-eviction','a'*40,disk_gib=384)
        gpu,_,_=BUILD(18,'cuda',32,'advised-eviction','a'*40,cuda_path='/trusted/plugin.so')
        self.assertEqual(cpu['Environment'],gpu['Environment'])
        self.assertEqual(cpu['Budget']['LocalFileBytes'],384<<30)
        self.assertEqual(cpu['Budget']['Memory']['TotalBytes'],32<<30)
        self.assertAlmostEqual(cpu['Model']['Cases'][0]['LocalSeconds'],row['seconds']-row['unchanged_transport_seconds'])
        for config in (cpu,gpu):
            self.assertEqual(len(config['Variants']),6)
            self.assertEqual([v['Full']['TransposeReaders']for v in config['Variants']],[0,0,4,4,16,16])
            self.assertEqual(config['Variants'][::2],[c['Options']for c in config['Model']['Cases']])
            self.assertTrue(all(v['ResidentFormat']=='serialized' for v in config['Variants'][1::2]))
            self.assertTrue(all(c['SerializedCache']['PrepareBytesPerSecond']>0 for c in config['Model']['Cases']))
            self.assertNotIn('ResidentScope',config['Variants'][0])
            self.assertEqual(config['Variants'][0]['Full']['TransposeReaders'],0)
        warm,_,_=BUILD(18,'cpu',32,'warm','a'*40)
        self.assertNotEqual(warm['Environment'],cpu['Environment'])
        larger,_,_=BUILD(18,'cpu',64,'advised-eviction','a'*40)
        self.assertEqual(larger['Model']['Cases'][0]['LocalSeconds'],cpu['Model']['Cases'][0]['LocalSeconds'])
        zero,_,_=BUILD(18,'cpu',32,'advised-eviction','a'*40,reader_transfer=0)
        self.assertEqual(len({c['LocalSeconds']for c in zero['Model']['Cases']}),1)
        self.assertEqual(len({r['shuffle_proxy_seconds']for r in row['reader_ledgers']}),1)
        serial,_,_=BUILD(18,'cpu',32,'advised-eviction','a'*40,readers=0)
        self.assertEqual(serial['Model']['Cases'][0]['LocalSeconds'],cpu['Model']['Cases'][0]['LocalSeconds'])
        off,_,_=BUILD(18,'cpu',32,'warm','a'*40,cache_policy='off')
        self.assertEqual(len(off['Variants']),3)
        self.assertTrue(all('SerializedCache' not in c for c in off['Model']['Cases']))
        self.assertNotEqual(off['Environment'],warm['Environment'])
        with self.assertRaises(ValueError):BUILD(18,'cuda',32,'warm','a'*40)
        with self.assertRaises(ValueError):BUILD(18,'cpu',32,'warm','a'*40,input_mib=float('nan'))

    def test_worker_components_and_four_worker_control(self):
        base,row,_=BUILD(18,'cpu',32,'warm','a'*40)
        for workers in (8,16):
            changed,ledger,_=BUILD(18,'cpu',32,'warm','a'*40,workers=workers)
            self.assertEqual(changed['Environment'],base['Environment'])
            self.assertTrue(all(v['Workers']==workers for v in changed['Variants']))
            self.assertLess(changed['Model']['Cases'][0]['LocalSeconds'],base['Model']['Cases'][0]['LocalSeconds'])
            delta=ledger['worker_ledger']['delta_seconds']
            self.assertAlmostEqual(changed['Model']['Cases'][0]['LocalSeconds']-base['Model']['Cases'][0]['LocalSeconds'],delta)
            zero,_,_=BUILD(18,'cpu',32,'warm','a'*40,workers=workers,worker_transfer=0)
            self.assertEqual(zero['Model']['Cases'][0]['LocalSeconds'],base['Model']['Cases'][0]['LocalSeconds'])
            self.assertEqual(changed['Model']['Upload'],base['Model']['Upload'])
            self.assertEqual(changed['Model']['Code'],base['Model']['Code'])
            self.assertEqual(ledger['reader_ledgers'],row['reader_ledgers'])
        with self.assertRaises(ValueError):BUILD(18,'cpu',32,'warm','a'*40,workers=32)
        with self.assertRaises(ValueError):BUILD(18,'cuda',32,'warm','a'*40,cuda_path='/trusted/plugin.so',workers=16)
        with self.assertRaises(ValueError):BUILD(18,'cpu',32,'warm','a'*40,worker_transfer=float('nan'))


if __name__=='__main__':unittest.main()
