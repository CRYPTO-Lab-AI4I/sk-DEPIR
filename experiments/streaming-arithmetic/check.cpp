// Independent carryless convolution and long division;not the native bit loop.
#include "encoding/liftrs-cpp/transform.hpp"
#include <iostream>
#include <random>
uint32_t reference(uint32_t a,uint32_t b,unsigned s,uint32_t polynomial) {
  uint64_t value=0;
  for(unsigned i=0;i<s;i++)for(unsigned j=0;j<s;j++)
    value^=uint64_t(((a>>i)&1)&((b>>j)&1))<<(i+j);
  for(int i=2*s-2;i>=int(s);i--)if(value&(uint64_t(1)<<i))
    value^=uint64_t(polynomial)<<(i-s);
  return value;
}
int main() {
  std::mt19937_64 random(104);
  const uint32_t polynomials[]={0x1002d,0x20009,0x40081,0x100009};
  unsigned index=0;
  for(unsigned s:{16u,17u,18u,20u}) {
    liftrs::Field64 f;f.s=s;f.polynomial=polynomials[index++];f.q=uint64_t(1)<<(2*s);
    uint32_t mask=(1u<<s)-1;
    // Algebraic formula identity holds for any canonical delta;the Go matrix
    // tests separately validate the actual irreducible-tower choice.
    for(uint32_t delta:{1u,2u,1u<<(s-1),mask}) {
      f.delta=delta;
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
  std::cout<<"32768 wide arithmetic oracle cases passed;mode="<<LIFTRS_FIELD_SHORTCUTS<<"\n";
}
