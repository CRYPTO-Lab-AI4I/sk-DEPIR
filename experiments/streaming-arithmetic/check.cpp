// Independent carryless convolution and long division;not the native bit loop.
#include "encoding/liftrs-cpp/arithmetic.hpp"
#include <iostream>
#include <random>
#include "oracle.hpp"
int main(int argc,char **argv) {
  const int runtime_mode=argc==2?std::stoi(argv[1]):-1;
  if(runtime_mode < -1 || runtime_mode > 1)return 3;
  std::mt19937_64 random(104);
  const uint32_t polynomials[]={0x1002d,0x20009,0x40081,0x100009};
  unsigned index=0;
  for(unsigned s:{16u,17u,18u,20u}) {
    liftrs::Field64 f;f.s=s;f.polynomial=polynomials[index++];f.q=uint64_t(1)<<(2*s);f.prepare_fast();if(runtime_mode>=0)f.configure_arithmetic(runtime_mode);
    uint32_t mask=(1u<<s)-1;
    // Algebraic formula identity holds for any canonical delta;the Go matrix
    // tests separately validate the actual irreducible-tower choice.
    for(uint32_t delta:{1u,2u,1u<<(s-1),mask}) {
      f.delta=delta;
      for(uint64_t coefficient:{uint64_t(0),uint64_t(1),uint64_t(mask),f.q-1,uint64_t(1)<<s}) {
        auto native=liftrs::constant_product(f,coefficient);
        auto imported=native;
        imported.rows.resize(((2*s+3)/4)*16);
        for(size_t j=0;j<imported.rows.size();j++)
          imported.rows[j]=f.mul(coefficient,(uint64_t(j%16)<<(4*(j/16)))&(f.q-1));
        for(unsigned trial=0;trial<32;trial++) {
          uint64_t y=random()&(f.q-1);
          uint32_t a=coefficient&mask,b=coefficient>>s,c=y&mask,d=y>>s;
          auto mul=[&](uint32_t v,uint32_t w){return reference(v,w,s,f.polynomial);};
          uint64_t want=uint64_t(mul(a,c)^mul(delta,mul(b,d)))|
            (uint64_t(mul(a,d)^mul(b,c)^mul(b,d))<<s);
          if(native.mul(f,y)!=want || imported.mul(f,y)!=want)return 2;
        }
      }
      for(unsigned trial=0;trial<2048;trial++) {
        uint64_t x=random()&(f.q-1),y=random()&(f.q-1);
        switch(trial%8) {
        case 0:x=0;break;case 1:x=1;break;case 2:y=0;break;
        case 3:y=1;break;case 4:x&=mask;break;case 5:x=uint64_t(1)<<s;break;
        }
        uint32_t a=x&mask,b=x>>s,c=y&mask,d=y>>s;
        auto mul=[&](uint32_t v,uint32_t w){return reference(v,w,s,f.polynomial);};
        uint64_t want=uint64_t(mul(a,c)^mul(delta,mul(b,d)))|
          (uint64_t(mul(a,d)^mul(b,c)^mul(b,d))<<s);
        if(f.mul(x,y)!=want)return 1;
      }
    }
  }
  std::cout<<"32768 wide arithmetic oracle cases passed;mode="<<LIFTRS_FIELD_SHORTCUTS<<";runtime_mode="<<runtime_mode<<";product_bits="<<LIFTRS_PRODUCT_BITS<<";native/imported constant tables checked\n";
}
