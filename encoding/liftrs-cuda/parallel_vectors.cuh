#pragma once
// Parallel sparse vector stages shared by legacy host-backed and wide tiled
// executors. Each thread owns one butterfly pair. Quotient correction reads
// only the unchanged upper range; inverse unjoin reads an immutable snapshot.
// Local layout is contiguous or coefficient-major; affine origins retain Word
// width so s17/s18 global coordinates are never truncated to32 bits.
#include "transform.cuh"
namespace liftrs_cuda::parallel {
struct BackedPair {
  size_t vector, group, j, length, vectors;
};
__host__ __device__ inline BackedPair backed_pair(size_t i, size_t n,
    unsigned level, unsigned k, bool contiguous) {
  const size_t length = size_t(1) << level, vectors = n / length,
               half = size_t(1) << k;
  const size_t vector = contiguous ? i / (length / 2) : i % vectors,
               pair = contiguous ? i % (length / 2) : i / vectors;
  return {vector, (pair / half) * 2 * half, pair % half, length, vectors};
}
__host__ __device__ inline size_t backed_index(const BackedPair &b,
    size_t coefficient, bool contiguous) {
  return contiguous ? b.vector * b.length + coefficient
                    : coefficient * b.vectors + b.vector;
}
template<class Word, class Metadata>
__global__ void backed_quotient(Word *data, size_t n, const Metadata *matrix,
    bool columns, bool contiguous, unsigned k, const uint32_t *log,
    const uint32_t *powers) {
  const size_t i = size_t(blockIdx.x) * blockDim.x + threadIdx.x;
  if (i >= n / 2) return;
  const auto &m = *matrix;
  const auto &p = columns ? m.columns : m.rows;
  const unsigned level = columns ? m.dimension - m.split : m.split;
  const auto b = backed_pair(i, n, level, k, contiguous);
  const size_t half = size_t(1) << k;
  if (b.j >= half / 2) return;
  const size_t target = backed_index(b, b.group + half + b.j, contiguous);
  Word value = data[target];
  // Lower degrees are <=half/2: every source is in the unchanged upper range.
  for (unsigned t = 0; t + 1 < p.count[k]; t++)
    if (p.degree[k][t] > b.j)
      value ^= liftrs_cuda::multiply(p.coef[k][t],
          data[backed_index(b, b.group + 2 * half + b.j - p.degree[k][t], contiguous)],
          m.s, m.delta, log, powers);
  data[target] = value;
}
template<class Word, class Metadata>
__global__ void backed_butterfly(const Word *src, Word *dst, size_t n,
    const Metadata *matrix, bool columns, bool inverse, bool contiguous,
    unsigned k, size_t first_vector, const uint32_t *log, const uint32_t *powers) {
  const size_t i = size_t(blockIdx.x) * blockDim.x + threadIdx.x;
  if (i >= n / 2) return;
  const auto &m = *matrix;
  const auto &p = columns ? m.columns : m.rows;
  const unsigned level = columns ? m.dimension - m.split : m.split;
  const auto b = backed_pair(i, n, level, k, contiguous);
  const size_t half = size_t(1) << k;
  Word point = columns ? Word(0) : Word((b.vector + first_vector) * b.length);
  for (unsigned bit = 0; bit < level; bit++)
    if ((b.group >> bit) & 1) point ^= p.basis[bit];
  Word c = 0;
  for (unsigned bit = 0; bit < 2 * m.s; bit++)
    if ((point >> bit) & 1) c ^= p.values[k][bit];
  const size_t lo = backed_index(b, b.group + b.j, contiguous),
               hi = backed_index(b, b.group + half + b.j, contiguous);
  Word a = src[lo], q = src[hi];
  if (inverse) {
    q = liftrs_cuda::multiply(p.inverse[k], Word(a ^ q), m.s, m.delta, log, powers);
    dst[lo] = a ^ liftrs_cuda::multiply(c, q, m.s, m.delta, log, powers);
    dst[hi] = q;
  } else {
    for (unsigned t = 0; t + 1 < p.count[k]; t++)
      if (p.degree[k][t] <= b.j)
        a ^= liftrs_cuda::multiply(p.coef[k][t],
            src[backed_index(b, b.group + half + b.j - p.degree[k][t], contiguous)],
            m.s, m.delta, log, powers);
    const Word left = a ^ liftrs_cuda::multiply(c, q, m.s, m.delta, log, powers);
    dst[lo] = left;
    dst[hi] = left ^ liftrs_cuda::multiply(p.delta[k], q, m.s, m.delta, log, powers);
  }
}
template<class Word, class Metadata>
__global__ void backed_unjoin(const Word *src, Word *dst, size_t n,
    const Metadata *matrix, bool columns, bool contiguous, unsigned k,
    const uint32_t *log, const uint32_t *powers) {
  const size_t i = size_t(blockIdx.x) * blockDim.x + threadIdx.x;
  if (i >= n / 2) return;
  const auto &m = *matrix;
  const auto &p = columns ? m.columns : m.rows;
  const unsigned level = columns ? m.dimension - m.split : m.split;
  const auto b = backed_pair(i, n, level, k, contiguous);
  const size_t half = size_t(1) << k;
  const size_t lo = backed_index(b, b.group + b.j, contiguous),
               hi = backed_index(b, b.group + half + b.j, contiguous);
  Word a = src[lo], q = src[hi];
  // Both outputs read the same immutable joined quotient snapshot.
  for (unsigned t = 0; t + 1 < p.count[k]; t++) {
    const size_t d = p.degree[k][t];
    if (d <= b.j)
      a ^= liftrs_cuda::multiply(p.coef[k][t],
          src[backed_index(b, b.group + half + b.j - d, contiguous)],
          m.s, m.delta, log, powers);
    else
      q ^= liftrs_cuda::multiply(p.coef[k][t],
          src[backed_index(b, b.group + 2 * half + b.j - d, contiguous)],
          m.s, m.delta, log, powers);
  }
  dst[lo] = a;
  dst[hi] = q;
}
} // namespace liftrs_cuda::parallel
