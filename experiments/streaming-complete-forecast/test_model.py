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

if __name__=='__main__':unittest.main()
