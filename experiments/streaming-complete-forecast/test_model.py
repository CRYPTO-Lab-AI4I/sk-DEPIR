"""Projection arithmetic self-checks,not accuracy claims."""
import unittest
import model

class ModelTests(unittest.TestCase):
 def test_stage_scale(self):
  self.assertEqual(model.stage_scale(17,17,'coefficient'),1)
  self.assertAlmostEqual(model.stage_scale(17,18,'coefficient'),4*18/17)
  self.assertAlmostEqual(model.stage_scale(16,17,'coefficient'),8*17/16)
  self.assertAlmostEqual(model.stage_scale(16,17,'output'),4*17/16)
  self.assertAlmostEqual(model.stage_scale(17,16,'coefficient')*model.stage_scale(16,17,'coefficient'),1)
 def test_curve_units_and_zero(self):
  file=dict(backend='cpu',case='file',seconds=10,plan=dict(Header=dict(N=16)))
  serial=dict(backend='cpu',case='pipeline-full',seconds=5,plan=dict(ResidentPoolBytes=48))
  native=dict(backend='cpu',seconds=2,plan=dict(ResidentPoolBytes=64,Options=dict(ResidentFormat='native')))
  curves=model.coupled_curves([file,serial],[native],'cpu')
  self.assertEqual(curves['serialized'],[dict(Fraction=0,Ratio=1),dict(Fraction=1,Ratio=.5)])
  self.assertEqual(curves['native'],[dict(Fraction=0,Ratio=1),dict(Fraction=1,Ratio=.2)])

 def test_measured_field_curves_preserve_regression_and_proxy(self):
  rows=[]
  for s in (16,18):
   width=4 if s==16 else 8;stored=(2*s+7)//8
   for fmt,percent,seconds in (('serialized',0,10),('serialized',3,9),('native',3,11),('serialized',100,8),('native',100,7)):
    rows.append(dict(s=s,backend='cpu',coverage_percent=percent,format=fmt,elements=100,native_width=width,stored_width=stored,cache_bytes=percent*(width if fmt=='native'else stored),seconds=seconds))
  source,curve=model.measured_width_curves(rows,16,'cpu')
  self.assertEqual(source,16);self.assertEqual(curve['native'][1],dict(Fraction=.03,Ratio=1.1))
  source,curve=model.measured_width_curves(rows,17,'cpu')
  self.assertEqual(source,18);self.assertEqual(curve['serialized'][1],dict(Fraction=.03,Ratio=.9))

if __name__=='__main__':unittest.main()
