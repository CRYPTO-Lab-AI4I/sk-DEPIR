#pragma once
// Included inside the preparation executor namespace; shared bounded source view.
// Each source window is a snapshot: quotient sources lie in the untouched
// upper quarter, and remainder sources in the completed upper half. Distinct
// target tiles never feed each other within a pass. Overlapping source windows
// therefore contain identical values; the first matching window is sufficient.
template <class Word> struct TaylorWindow {
  using word_type = Word;
  Word *data;
  const Matrix<Word> *matrix;
  size_t block, half, first, count;
  unsigned level;
  bool quotient;
  __device__ Word &operator[](size_t index) const {
    const size_t target = block + (quotient ? half : 0) + first;
    if (index >= target && index - target < count)
      return data[index - target];
    const auto &terms = matrix->taylor[level];
    for (unsigned t = 0; t < terms.count; t++) {
      const size_t source = block + (quotient ? 2 * half : half) + first - size_t(terms.degree[t]);
      if (index >= source && index - source < count)
        return data[(t + 1) * count + index - source];
    }
    // A missing source would silently corrupt arithmetic; fail the kernel instead.
    asm("trap;");
    return data[0];
  }
};
// Compact union source view. The host derives and validates each span against
// immutable matrix degrees before upload; target/source ownership is unchanged.
// The recurrence below remains shared with packed and resident Taylor windows.
template<class Word>struct TaylorUnionWindow {
  using word_type=Word;
  struct Span{uint64_t first,end,packed;};
  Word*data;const Matrix<Word>*matrix;
  size_t block,half,first,count;unsigned level;bool quotient;
  unsigned spans_count;Span spans[21];
  __device__ Word&operator[](size_t index)const {
    const size_t target=block+(quotient?half:0)+first;
    if(index>=target && index-target<count)return data[index-target];
    for(unsigned j=0;j<spans_count;j++) {
      const auto &span=spans[j];
      if(index>=span.first && index<span.end)return data[span.packed+index-span.first];
    }
    asm("trap;");return data[0];
  }
};
template <class View>
__global__ void window_taylor(View view, size_t first_index,
                               const uint32_t *logs, const uint32_t *powers) {
  using Word = typename View::word_type;
  const size_t j = size_t(blockIdx.x) * blockDim.x + threadIdx.x;
  if (j < view.count)
    liftrs_cuda::taylor_update<Word>(view, *view.matrix, view.level,
                                    first_index + j, view.quotient, logs, powers);
}
