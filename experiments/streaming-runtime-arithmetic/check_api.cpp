// Mixed private-owner C ABI regression,ordinary build flags only.
#include "encoding/liftrs-cpp/wide_api.h"
#include "encoding/liftrs-cpp/canonical_api.h"
#include "encoding/liftrs-cpp/arithmetic.hpp"
#include <array>
#include <iostream>
int main() {
 if(!liftrs_cpu_clmul_available()) {std::cout<<"runtime hardware unavailable;portable reference retained\n";return 0;}
 char error[512]{};
 for(unsigned s:{17u,18u}) {
  liftrs::Field64 f;f.s=s;f.polynomial=s==17?0x20009:0x40081;f.q=uint64_t(1)<<(2*s);
  for(f.delta=1;f.delta<(1u<<s);f.delta<<=1) {
   uint32_t trace=f.delta,x=trace;for(unsigned j=1;j<s;j++){x=f.base_mul(x,x);trace^=x;}if(trace==1)break;
  }
  liftrs_wide_matrix *portable=nullptr,*fast=nullptr;
  if(liftrs_wide_matrix_create(s,f.polynomial,f.delta,8,4,&portable,error,512)||liftrs_wide_matrix_create(s,f.polynomial,f.delta,8,4,&fast,error,512))return 1;
  if(liftrs_wide_matrix_arithmetic(portable,0,error,512)||liftrs_wide_matrix_arithmetic(fast,1,error,512))return 2;
  if(!liftrs_wide_matrix_arithmetic(portable,2,error,512))return 3;
  std::array<uint64_t,256> input{},a{},b{},scratch{};uint64_t ns=0,stages[3]{};
  for(size_t j=0;j<input.size();j++)input[j]=((j+1)*uint64_t(0x9e3779b97f4a7c15))&(f.q-1);
  a=b=input;
  if(liftrs_wide_matrix_apply(portable,a.data(),scratch.data(),256,4,0,&ns,stages,error,512)||liftrs_wide_matrix_apply(fast,b.data(),scratch.data(),256,4,0,&ns,stages,error,512)||a!=b)return 4;
  liftrs_wide_matrix_destroy(fast);
  if(liftrs_wide_matrix_apply(portable,a.data(),scratch.data(),256,4,1,&ns,stages,error,512)||a!=input)return 5;
  liftrs_wide_matrix_destroy(portable);
  uint64_t omega=uint64_t(1)<<s;while(!liftrs::is_primitive(f,omega))++omega;
  liftrs_canonical *p=nullptr,*q=nullptr;
  if(liftrs_canonical_create(s,f.polynomial,f.delta,omega,&p,error,512)||liftrs_canonical_create(s,f.polynomial,f.delta,omega,&q,error,512))return 6;
  if(liftrs_canonical_arithmetic(p,0,error,512)||liftrs_canonical_arithmetic(q,1,error,512))return 7;
  uint64_t data[4]={1,2,3,7},left[4]{},right[4]{};uint32_t x=0,y=0;
  if(liftrs_canonical_tags(p,data,4,8,left,4,uint64_t(1)<<32,4,&x,error,512)||liftrs_canonical_tags(q,data,4,8,right,4,uint64_t(1)<<32,4,&y,error,512)||x!=y)return 8;
  for(unsigned j=0;j<4;j++)if(left[j]!=right[j])return 9;
  liftrs_canonical_destroy(q);liftrs_canonical_destroy(p);
 }
 std::cout<<"mixed portable/clmul matrices and high-origin canonical tags passed\n";
}
