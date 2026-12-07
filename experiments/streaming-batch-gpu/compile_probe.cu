// Compile-only instantiations: real metadata at both extension word widths.
#include "../../encoding/liftrs-cuda/parallel_vectors.cuh"
#include "../../encoding/liftrs-cuda/preparation_plan.hpp"
template<class Word> void instantiate(Word *a, Word *b,
    liftrs_cuda::preparation::Matrix<Word> *m, uint32_t *log, uint32_t *powers) {
  liftrs_cuda::parallel::backed_quotient<<<1,256>>>(a,16,m,false,false,1,log,powers);
  liftrs_cuda::parallel::backed_butterfly<<<1,256>>>(a,b,16,m,false,false,false,1,0,log,powers);
  liftrs_cuda::parallel::backed_unjoin<<<1,256>>>(b,a,16,m,false,false,1,log,powers);
}
template void instantiate(uint32_t *,uint32_t *,liftrs_cuda::preparation::Matrix<uint32_t> *,uint32_t *,uint32_t *);
template void instantiate(uint64_t *,uint64_t *,liftrs_cuda::preparation::Matrix<uint64_t> *,uint32_t *,uint32_t *);
