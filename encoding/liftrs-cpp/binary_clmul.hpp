#pragma once
// Optional polynomial-basis base-field acceleration. No change of coordinates,
// instruction-set requirement on ordinary builds,or constant-time claim.
// CUDA host metadata keeps the portable builder;CPU dispatch lives in the
// native C++ library and is never compiled into a device kernel.
#include <cstdint>
#ifndef LIFTRS_FIELD_CLMUL
#define LIFTRS_FIELD_CLMUL 0
#endif
#if LIFTRS_FIELD_CLMUL != 0 && LIFTRS_FIELD_CLMUL != 1
#error "LIFTRS_FIELD_CLMUL must be0 or1"
#endif
#if !defined(__CUDACC__) && defined(__x86_64__) && (defined(__GNUC__) || defined(__clang__))
#define LIFTRS_HAS_FIELD_CLMUL 1
#include <wmmintrin.h>
#else
#define LIFTRS_HAS_FIELD_CLMUL 0
#endif
namespace liftrs::binary_cpu {
struct Reduction {
  uint32_t degree=0, polynomial=0, reciprocal=0;
  bool shortcuts=false;
  static bool supported() {
    // Explicit initialization also covers non-C++ hosts such as Go/cgo.
    // A function-local static serializes the first feature check across owners.
#if LIFTRS_HAS_FIELD_CLMUL
    static const bool value=[] {
      __builtin_cpu_init();
      return bool(__builtin_cpu_supports("pclmul"));
    }();
    return value;
#else
    return false;
#endif
  }
  void prepare(unsigned s,uint32_t p) {
    degree=polynomial=reciprocal=0;
    if(s<2 || s>20 || (p>>s)!=1 || !(p&1) || !supported())return;
    // Polynomial long division computes floor(X^(2s)/p) once per immutable
    // field. No tables/domain arrays;the remainder is deliberately discarded.
    uint64_t value=uint64_t(1)<<(2*s),quotient=0;
    for(int bit=2*s;bit>=int(s);--bit)if(value&(uint64_t(1)<<bit)) {
      value^=uint64_t(p)<<(bit-s);
      quotient^=uint64_t(1)<<(bit-s);
    }
    degree=s;polynomial=p;reciprocal=uint32_t(quotient);
  }
  bool matches(unsigned s,uint32_t p)const {
    return reciprocal && degree==s && polynomial==p;
  }
#if LIFTRS_HAS_FIELD_CLMUL
  __attribute__((target("pclmul,sse2"),always_inline))
  static inline uint64_t product(uint64_t x,uint64_t y) {
    return uint64_t(_mm_cvtsi128_si64(_mm_clmulepi64_si128(
      _mm_set_epi64x(0,x),_mm_set_epi64x(0,y),0)));
  }
  __attribute__((target("pclmul,sse2")))
  uint32_t multiply(uint32_t a,uint32_t b)const {
    const uint64_t value=product(a,b);
    // Binary-polynomial Barrett reduction for deg(value)<2s:
    // q=floor(floor(value/X^(s-1))*floor(X^(2s)/p)/X^(s+1)).
    // The quotient can miss only its constant term,so one final XOR suffices.
    // Inputs have <s bits;all intermediate products have <=2s+1<=41 bits.
    const uint64_t q=product(value>>(degree-1),reciprocal)>>(degree+1);
    uint64_t remainder=value^product(q,polynomial);
    if(remainder&(uint64_t(1)<<degree))remainder^=polynomial;
    return uint32_t(remainder);
  }
#endif
};
} // namespace liftrs::binary_cpu
