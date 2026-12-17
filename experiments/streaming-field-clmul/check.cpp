// Exhaustive small-field reduction proof plus deterministic forced-fallback cases.
#include "encoding/liftrs-cpp/arithmetic.hpp"
#include "experiments/streaming-arithmetic/oracle.hpp"
#include <iostream>
int main(int argc,char **argv) {
 const int runtime_mode=argc==2?std::stoi(argv[1]):-1;
 if(runtime_mode < -1 || runtime_mode > 1)return 6;
 const uint32_t polynomials[]={0x7,0xb,0x13,0x25,0x43,0x83,0x11d};
 unsigned cases=0,active=0;
 for(unsigned s=2;s<=8;s++) {
  liftrs::Field64 f;f.s=s;f.polynomial=polynomials[s-2];f.q=uint64_t(1)<<(2*s);
  f.prepare_fast();if(runtime_mode>=0)f.configure_arithmetic(runtime_mode);active+=f.accelerated_base_product();
  for(uint32_t a=0;a<(1u<<s);a++)for(uint32_t b=0;b<(1u<<s);b++) {
   if(f.base_mul(a,b)!=reference(a,b,s,f.polynomial))return 1;
   ++cases;
  }
  // Public-field legacy fixtures can mutate metadata. The cached signature must
  // stop using a reciprocal from the previous polynomial before any multiply.
  f.polynomial^=2;
  if(f.accelerated_base_product())return 2;
  for(uint32_t a=0;a<(1u<<s);a++)
   if(f.base_mul(a,3)!=reference(a,3,s,f.polynomial))return 3;
#if LIFTRS_HAS_FIELD_CLMUL
  // Also exercise the dispatch fallback on a processor that supports PCLMUL.
  f.prepare_fast();if(runtime_mode>=0)f.configure_arithmetic(runtime_mode);f.base_reduction.reciprocal=0;
  if(f.accelerated_base_product())return 4;
  for(uint32_t a=0;a<(1u<<s);a++)
   if(f.base_mul(a,3)!=reference(a,3,s,f.polynomial))return 5;
#endif
 }
 std::cout<<"{\"exhaustive_cases\":"<<cases<<",\"active_fields\":"<<active
   <<",\"requested\":"<<(runtime_mode>=0?runtime_mode:LIFTRS_FIELD_CLMUL)<<",\"fallback_checks\":true}\n";
}
