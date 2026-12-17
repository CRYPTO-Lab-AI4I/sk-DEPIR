//go:build liftrs_cpp && cgo

#include "canonical_api.h"
#include "online.hpp"
#include "prepare_plan.hpp"
#include <cstdio>
#include <memory>

static_assert(sizeof(size_t)==8,"canonical tags require64-bit global offsets");
struct liftrs_canonical {
  liftrs::Field64 field;
  liftrs::ProductT<uint64_t> step;
  uint64_t omega;
};
namespace {
void fail(char *out,size_t cap,const char *message){if(out && cap)std::snprintf(out,cap,"%s",message);}
template<class Word>
void tags(const liftrs_canonical *p,const Word *input,size_t count,uint64_t *output,
          size_t output_count,uint64_t first,unsigned workers,uint32_t *parity){
  if(!count || count!=output_count || first>=p->field.q-1 || count>p->field.q-1-first ||
      count>SIZE_MAX/8 || (sizeof(Word)==4 && p->field.s>16))
    throw std::runtime_error("canonical tag extent/width");
  const auto a=reinterpret_cast<uintptr_t>(input),b=reinterpret_cast<uintptr_t>(output);
  const size_t ab=count*sizeof(Word),bb=count*8;
  if(a>UINTPTR_MAX-ab || b>UINTPTR_MAX-bb || (a<b+bb && b<a+ab))
    throw std::runtime_error("canonical tag overlapping buffers");
  for(size_t j=0;j<count;j++)if(uint64_t(input[j])>=(uint64_t(1)<<p->field.s))
    throw std::runtime_error("canonical coefficient outside base field");
  char phase[80];std::snprintf(phase,sizeof(phase),"canonical-tags-first-%llu",static_cast<unsigned long long>(first));
  liftrs::execution::ProgressScope scope(phase);
  std::atomic<uint32_t> sum{0};std::atomic<bool> bad{false};
  liftrs::execution::scatter_coordinates(p->field,p->omega,p->step,first,count,workers,8192,
      [&](size_t j){return input[j];},
      [&](size_t j,uint64_t point,uint32_t value){output[j]=(point<<p->field.s)|value;},
      [&](size_t,uint32_t value){sum.fetch_xor(value,std::memory_order_relaxed);},bad);
  if(bad.load())throw std::runtime_error("canonical coefficient range");
  *parity=sum.load();
}
}
extern "C" int liftrs_canonical_create(unsigned s,uint32_t polynomial,uint32_t delta,
    uint64_t omega,liftrs_canonical **out,char *error,size_t cap){
  if(out)*out=nullptr;
  try{
    if(!out)throw std::runtime_error("canonical owner output");
    auto p=std::make_unique<liftrs_canonical>();
    liftrs::preparation::set_field(p->field,s,polynomial,delta);
    if(!liftrs::is_primitive(p->field,omega))throw std::runtime_error("canonical primitive generator");
    p->omega=omega;p->step=liftrs::constant_product(p->field,omega);*out=p.release();return 0;
  }catch(const std::exception &e){fail(error,cap,e.what());return 1;}
}
extern "C" int liftrs_canonical_tags(const liftrs_canonical *p,const void *input,
    size_t count,unsigned width,uint64_t *output,size_t output_count,uint64_t first,
    unsigned workers,uint32_t *parity,char *error,size_t cap){
  try{
    if(!p||!input||!output||!parity||!workers||workers>64||(width!=4&&width!=8))
      throw std::runtime_error("canonical tag owner/buffers/workers");
    if(width==4)tags(p,static_cast<const uint32_t*>(input),count,output,output_count,first,workers,parity);
    else tags(p,static_cast<const uint64_t*>(input),count,output,output_count,first,workers,parity);
    return 0;
  }catch(const std::exception &e){fail(error,cap,e.what());return 1;}
}
extern "C" size_t liftrs_canonical_bytes(const liftrs_canonical *p){return p?sizeof(*p)+p->step.rows.capacity()*sizeof(uint64_t):0;}
extern "C" void liftrs_canonical_destroy(liftrs_canonical *p){delete p;}

extern "C" int liftrs_canonical_arithmetic(liftrs_canonical *p,unsigned mode,char *error,size_t cap) {
  try {
    if(!p)throw std::runtime_error("missing canonical owner");
    p->field.configure_arithmetic(mode);return 0;
  }catch(const std::exception &e){fail(error,cap,e.what());return 1;}
}
