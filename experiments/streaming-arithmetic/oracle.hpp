#pragma once
// Independent test-only carryless convolution and polynomial long division.
#include <cstdint>
inline uint32_t reference(uint32_t a,uint32_t b,unsigned s,uint32_t polynomial) {
  uint64_t value=0;
  for(unsigned i=0;i<s;i++)for(unsigned j=0;j<s;j++)
    value^=uint64_t(((a>>i)&1)&((b>>j)&1))<<(i+j);
  for(int i=2*s-2;i>=int(s);i--)if(value&(uint64_t(1)<<i))
    value^=uint64_t(polynomial)<<(i-s);
  return value;
}
