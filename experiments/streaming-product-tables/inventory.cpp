// Metadata-only full-geometry admission;never allocate a field grid.
#include "encoding/liftrs-cpp/prepare_plan.hpp"
#include <chrono>
#include <iostream>
using Matrix=liftrs::MatrixPlan<uint64_t>;
int main(int argc,char **argv) {
 const int runtime_mode=argc==2?std::stoi(argv[1]):-1;
 for(unsigned s:{17u,18u}) {
  liftrs::Field64 f;f.s=s;f.polynomial=s==17?0x20009:0x40081;f.q=uint64_t(1)<<(2*s);f.prepare_fast();if(runtime_mode>=0)f.configure_arithmetic(runtime_mode);
  for(f.delta=1;f.delta<(1u<<s);f.delta<<=1) {
   uint32_t trace=f.delta,x=trace;
   for(unsigned j=1;j<s;j++){x=f.base_mul(x,x);trace^=x;}
   if(trace==1)break;
  }
  if(f.delta>=(1u<<s))return 1;
  size_t large=0;
  for(unsigned dim:{21u,22u,2*s-1,2*s}) {
   auto start=std::chrono::steady_clock::now();
   auto m=liftrs::preparation::build_matrix<Matrix>(s,f.polynomial,f.delta,dim,dim/2);
   if(runtime_mode>=0){m->rows->transform.f.configure_arithmetic(runtime_mode);m->columns->transform.f.configure_arithmetic(runtime_mode);}
   size_t bytes=sizeof(*m)+m->rows->owned_bytes+m->columns->owned_bytes;
   if(dim>=2*s-1)large+=bytes;
   std::cout<<"{\"s\":"<<s<<",\"dimension\":"<<dim<<",\"table_bits\":"<<LIFTRS_PRODUCT_BITS
    <<",\"clmul_requested\":"<<(runtime_mode>=0?runtime_mode:LIFTRS_FIELD_CLMUL)<<",\"clmul_active\":"<<f.accelerated_base_product()<<",\"owned_metadata_bytes\":"<<bytes<<",\"setup_seconds\":"
    <<std::chrono::duration<double>(std::chrono::steady_clock::now()-start).count()<<"}\n"<<std::flush;
  }
  // Include conservative tagger/step-table allowance;actual backend is measured.
  if(large+(64u<<10)>(64u<<20))return 2;
 }
}
