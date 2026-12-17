#ifndef LIFTRS_CANONICAL_API_H
#define LIFTRS_CANONICAL_API_H
#include <stddef.h>
#include <stdint.h>
#ifdef __cplusplus
extern "C" {
#endif
/*64-bit host coordinates. Create retains only field/constant-step metadata and
 * checks a primitive generator. Tags borrow disjoint equal tiles, preserve input,
 * and write(position<<s)|base_value plus a tile XOR parity. first is the global
 * coefficient origin; exclude index N-1. width4 requires s<=16. Checks precede
 * writes; execution errors can leave output partial. No payload scratch/pointers
 * are retained. The caller combines parities into coordinate zero. */
typedef struct liftrs_canonical liftrs_canonical;
int liftrs_canonical_create(unsigned,uint32_t,uint32_t,uint64_t,liftrs_canonical**,char*,size_t);
/* Construction-only policy,0=portable/1=CLMUL+shortcuts;not concurrent mutation. */
int liftrs_canonical_arithmetic(liftrs_canonical*,unsigned,char*,size_t);
int liftrs_canonical_tags(const liftrs_canonical*,const void*,size_t,unsigned,uint64_t*,size_t,uint64_t,unsigned,uint32_t*,char*,size_t);
/* Metadata capacities, zero for null; excludes allocator/RSS and payload scratch. */
size_t liftrs_canonical_bytes(const liftrs_canonical*);
void liftrs_canonical_destroy(liftrs_canonical*);
#ifdef __cplusplus
}
#endif
#endif
