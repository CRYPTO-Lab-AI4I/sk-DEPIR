"""Projection arithmetic self-checks,not accuracy claims."""
import unittest
import model
import audit_arithmetic

class ModelTests(unittest.TestCase):
 def test_arithmetic_only_prices_matching_native_phases(self):
  anchor={'result':{'Plan':{'Header':{'Spec':{'FieldDegree':17}}},'Encoding':{'Coefficients':{'Rows':20e9,'Columns':40e9,'Taylor':900e9}}}}
  verified={'rows':[dict(s=18,backend='cpu',columns=c,baseline_seconds=10,candidate_seconds=5)for c in (False,True)]}
  result=model.arithmetic_phase_evidence(anchor,18,verified)
  scale=4*18/17
  self.assertAlmostEqual(result['EligibleSeconds'],60*scale)
  self.assertAlmostEqual(result['ArithmeticSavingsSeconds'],30*scale)
  with self.assertRaises(ValueError):model.arithmetic_phase_evidence(anchor,17,verified)
 def test_coupled_audit_uses_absolute_phase_savings(self):
  rows=[]
  for s in (17,18):
   for percent in (0,16):
    rows.append(dict(s=s,backend='cpu',coverage_percent=percent,phase_seconds={p:dict(portable=10,clmul=5)for p in ('Rows','Columns')}))
  result=audit_arithmetic.checks(rows)
  self.assertEqual(len(result),2)
  self.assertTrue(all(r['absolute_savings_change_percent']==0 for r in result))
  with self.assertRaises(AssertionError):audit_arithmetic.checks(rows[:-1])
 def test_union_prices_only_matched_taylor_response(self):
  anchor={'result':{'Plan':{'Header':{'Spec':{'FieldDegree':17}}},'Encoding':{'Coefficients':{'Taylor':100e9,'Transpose':900e9}}}}
  verified={'rows':[dict(s=18,backend='cpu',coverage_percent=c,change_percent=99,phase_seconds={'Taylor':dict(packed=10,union=v)})for c,v in ((0,6),(16,8))]}
  result=model.union_phase_evidence(anchor,18,'cpu',verified)
  self.assertAlmostEqual(result['Ratio'],.7)
  self.assertAlmostEqual(result['SavingsSeconds'],30*4*18/17)
  with self.assertRaises(ValueError):model.union_phase_evidence(anchor,18,'cuda',verified)
 def test_codec_matches_field_backend_policy_and_cache(self):
  rows=[dict(s=18,backend='cpu',codec='native',coverage_percent=c,change_percent=99,
        phase_seconds={'Taylor':dict(go=10,native=n)})for c,n in ((0,6),(16,8))]
  self.assertAlmostEqual(model.codec_phase_evidence(18,'cpu','native',{'rows':rows})['Ratio'],.7)
  for s,b,c in ((17,'cpu','native'),(18,'cuda','native'),(18,'cpu','native-decode'),(18,'cpu','go')):
   with self.assertRaises(ValueError):model.codec_phase_evidence(s,b,c,{'rows':rows})
  rows[1]['coverage_percent']=0
  with self.assertRaises(ValueError):model.codec_phase_evidence(18,'cpu','native',{'rows':rows})
 def test_layout_uses_only64m_layout_clocks(self):
  anchor={'result':{'Plan':{'Header':{'Spec':{'FieldDegree':17}}},'Encoding':{'Coefficients':{'Rows':100e9,'Columns':80e9}}}}
  arithmetic={'Evidence':[dict(phase=p,callback_ratio=.5)for p in ('Rows','Columns')]}
  rows=[]
  for layout,value in (('scalar',4),('native',2)):
   for columns in (False,True):
    for first in (0,99):
     rows.append(dict(s=18,words=1<<23,columns=columns,first=first,vector_layout=layout,
       samples=[dict(backend=b,file_phase=dict(layout_seconds=value,phase_seconds=10))for b in ('cpu','cuda')for _ in range(2)]))
  result=model.layout_phase_evidence(anchor,18,'cpu',arithmetic,rows)
  self.assertAlmostEqual(result[0]['Fraction'],.2)
  self.assertAlmostEqual(result[0]['ArithmeticSavingsSeconds'],50*4*18/17)
  for row in rows:row['words']=1<<20
  with self.assertRaises(ValueError):model.layout_phase_evidence(anchor,18,'cpu',arithmetic,rows)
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

class CombinedEvidenceTests(unittest.TestCase):
 def test_each_sample_preserved_and_normalized_with_its_own_repeat(self):
  def r(percent,seconds,repeat=0):
   return dict(s=18,backend='cuda',format='serialized',coverage_percent=percent,seconds=seconds,repeat=repeat)
  rows,evidence=model.combined_width_evidence([r(0,10),r(3,8)],[r(0,20),r(3,22),r(0,40,1),r(3,40,1)])
  point=next(p for p in evidence if p['coverage_percent']==3)
  self.assertAlmostEqual(point['mean_ratio'],(.8+1.1+1)/3)
  self.assertEqual((point['min_ratio'],point['max_ratio'],len(point['samples'])),(.8,1.1,3))

if __name__=='__main__':unittest.main()
