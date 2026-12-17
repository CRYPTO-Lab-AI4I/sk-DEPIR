//go:build liftrs_cpp && cgo

#include "wide_api.h"
#include "taylor_union.hpp"
#include "online.hpp"
#include "prepare_plan.hpp"
#include <cstdio>
#include <cstring>
#include <limits>
#include <memory>

struct liftrs_wide_plan : liftrs::TransformPlan<uint64_t> {};
struct liftrs_wide_matrix : liftrs::MatrixPlan<uint64_t, liftrs_wide_plan> {};
namespace {
void fail(char *error, size_t capacity, const char *text) {
  if (error && capacity)
    std::snprintf(error, capacity, "%s", text);
}
void field(liftrs::Field64 &f, unsigned s, uint32_t polynomial, uint32_t delta) {
  liftrs::preparation::set_field(f, s, polynomial, delta);
}
void inputs(const liftrs::Field64 &f, const uint64_t *data, size_t count) {
  for (size_t i = 0; i < count; i++)
    if (data[i] >= f.q)
      throw std::runtime_error("wide input outside field");
}
uint64_t elapsed(std::chrono::steady_clock::time_point start) {
  return std::chrono::duration_cast<std::chrono::nanoseconds>(
             std::chrono::steady_clock::now() - start)
      .count();
}
} // namespace
extern "C" int liftrs_wide_plan_create(unsigned s, uint32_t polynomial, uint32_t delta,
                                       const uint64_t *basis, size_t levels,
                                       liftrs_wide_plan **out, char *error,
                                       size_t capacity) {
  if (out)
    *out = nullptr;
  try {
    if (!out)
      throw std::runtime_error("missing wide handle");
    *out = liftrs::preparation::build_transform<liftrs_wide_plan>(s, polynomial, delta,
                                                                  basis, levels)
               .release();
    return 0;
  } catch (const std::exception &e) {
    fail(error, capacity, e.what());
    return 1;
  }
}
extern "C" int liftrs_wide_plan_apply(const liftrs_wide_plan *p, uint64_t *data,
                                      size_t count, uint64_t start, int inverse,
                                      uint64_t *ns, char *error, size_t capacity) {
  try {
    if (!p || !data || !ns || (inverse != 0 && inverse != 1) || !count ||
        (count & (count - 1)) || count > (uint64_t(1) << p->transform.terms.size()) ||
        start >= p->transform.f.q)
      throw std::runtime_error("invalid wide transform call");
    auto begin = std::chrono::steady_clock::now();
    inputs(p->transform.f, data, count);
    p->transform.apply(data, count, inverse != 0, start);
    *ns = elapsed(begin);
    return 0;
  } catch (const std::exception &e) {
    fail(error, capacity, e.what());
    return 1;
  }
}
extern "C" size_t liftrs_wide_plan_bytes(const liftrs_wide_plan *p) {
  return p ? p->owned_bytes : 0;
}
extern "C" void liftrs_wide_plan_destroy(liftrs_wide_plan *p) {
  delete p;
}
extern "C" int liftrs_wide_matrix_create(unsigned s, uint32_t polynomial,
                                         uint32_t delta, unsigned dim, unsigned split,
                                         liftrs_wide_matrix **out, char *error,
                                         size_t capacity) {
  if (out)
    *out = nullptr;
  try {
    if (!out || !split || split >= dim || s < 2 || s > 20 || dim > 2 * s)
      throw std::runtime_error("invalid wide matrix dimensions");
    auto m = liftrs::preparation::build_matrix<liftrs_wide_matrix>(s, polynomial, delta,
                                                                   dim, split);
    *out = m.release();
    return 0;
  } catch (const std::exception &e) {
    fail(error, capacity, e.what());
    return 1;
  }
}
extern "C" int liftrs_wide_matrix_apply(const liftrs_wide_matrix *m, uint64_t *data,
                                        uint64_t *scratch, size_t count,
                                        unsigned workers, int inverse, uint64_t *ns,
                                        uint64_t *stages, char *error,
                                        size_t capacity) {
  try {
    if (!m || !data || !scratch || !ns || !stages || !workers || workers > 64 ||
        (inverse != 0 && inverse != 1) || count != (uint64_t(1) << m->dim))
      throw std::runtime_error("invalid wide matrix call");
    const auto bytes = count * sizeof(uint64_t), a = reinterpret_cast<uintptr_t>(data),
               b = reinterpret_cast<uintptr_t>(scratch);
    if (a > std::numeric_limits<uintptr_t>::max() - bytes ||
        b > std::numeric_limits<uintptr_t>::max() - bytes ||
        (a < b + bytes && b < a + bytes))
      throw std::runtime_error("wide matrix buffers overlap");
    auto begin = std::chrono::steady_clock::now();
    inputs(m->rows->transform.f, data, count);
    liftrs::execution::matrix(false, count, m->rows.get(), m->columns.get(), data,
                              scratch, count, m->split, workers, inverse, stages);
    *ns = elapsed(begin);
    return 0;
  } catch (const std::exception &e) {
    fail(error, capacity, e.what());
    return 1;
  }
}
namespace {
template<class Word>
void matrix_vectors(const liftrs_wide_matrix *m, Word *data, size_t words,
    uint64_t *scratch, size_t scratch_words, unsigned workers, bool columns,
    bool inverse, uint64_t first, uint64_t count) {
  const size_t length=size_t(1)<<(columns?m->dim-m->split:m->split);
  const uint64_t jobs=(uint64_t(1)<<m->dim)/length;
  if (!count || first>jobs || count>jobs-first || count>SIZE_MAX/length ||
      words!=count*length || words>SIZE_MAX/sizeof(Word) ||
      scratch_words>SIZE_MAX/sizeof(uint64_t))
    throw std::runtime_error("bounded CPU vector extent/origin");
  const size_t active=std::min<uint64_t>(workers,count);
  if (active>SIZE_MAX/length || scratch_words<active*length)
    throw std::runtime_error("bounded CPU vector scratch cap");
  const auto a=reinterpret_cast<uintptr_t>(data), b=reinterpret_cast<uintptr_t>(scratch);
  const size_t ab=words*sizeof(Word),bb=scratch_words*sizeof(uint64_t);
  if (a>UINTPTR_MAX-ab || b>UINTPTR_MAX-bb || (a<b+bb && b<a+ab))
    throw std::runtime_error("bounded CPU vector buffer overlap");
  const auto &plan=(columns?m->columns:m->rows)->transform;
  if (sizeof(Word)==4 && plan.f.q>(uint64_t(1)<<32))
    throw std::runtime_error("bounded CPU vector slot width");
  for (size_t j=0;j<words;j++)
    if (uint64_t(data[j])>=plan.f.q)
      throw std::runtime_error("bounded CPU vector field value");
  // One contiguous scratch vector per active worker; no per-vector allocations.
  // Interleaved caller layout matches the bounded GPU stage's local indexing.
  liftrs::execution::parallel_jobs(active,unsigned(active),[&](size_t worker) {
    uint64_t *local=scratch+worker*length;
    for (uint64_t vector=worker;vector<count;vector+=active) {
      for (size_t k=0;k<length;k++) local[k]=data[k*count+vector];
      plan.apply(local,length,inverse,columns?0:(first+vector)*length);
      for (size_t k=0;k<length;k++) data[k*count+vector]=Word(local[k]);
    }
  });
}
} // namespace
extern "C" int liftrs_wide_matrix_vectors(const liftrs_wide_matrix *m,
    void *data,size_t words,unsigned width,uint64_t *scratch,size_t scratch_words,
    unsigned workers,int columns,int inverse,uint64_t first,uint64_t count,
    uint64_t *ns,char *error,size_t capacity) {
  try {
    if (!m || !data || !scratch || !ns || !workers || workers>64 ||
        (columns!=0 && columns!=1) || (inverse!=0 && inverse!=1) ||
        (width!=4 && width!=8))
      throw std::runtime_error("bounded CPU vector arguments");
    const auto began=std::chrono::steady_clock::now();
    if (width==4) matrix_vectors(m,static_cast<uint32_t *>(data),words,scratch,
        scratch_words,workers,columns!=0,inverse!=0,first,count);
    else matrix_vectors(m,static_cast<uint64_t *>(data),words,scratch,
        scratch_words,workers,columns!=0,inverse!=0,first,count);
    *ns=elapsed(began);return 0;
  } catch (const std::exception &e) { fail(error,capacity,e.what());return 1; }
}
extern "C" size_t liftrs_wide_matrix_bytes(const liftrs_wide_matrix *m) {
  return m ? sizeof(*m) + m->rows->owned_bytes + m->columns->owned_bytes : 0;
}
extern "C" void liftrs_wide_matrix_destroy(liftrs_wide_matrix *m) {
  delete m;
}

// Complete wide encoding shares online.hpp with all32-bit storage modes.
#include "wide_online.hpp"

extern "C" int liftrs_wide_matrix_taylor(const liftrs_wide_matrix *m,
    void *data, size_t words, unsigned width, unsigned workers,
    unsigned first, unsigned end, int inverse, uint64_t *ns,
    char *error, size_t capacity) {
  try {
    if (!m || !data || !ns || !workers || workers>64 ||
        (width!=4 && width!=8) || (inverse!=0 && inverse!=1) ||
        first>=end || end>m->dim-m->split || !words ||
        words>(uint64_t(1)<<m->dim) || words>SIZE_MAX/width ||
        words%(size_t(1)<<(m->split+end)))
      throw std::runtime_error("bounded CPU Taylor blocks/levels/width");
    const auto &f=m->rows->transform.f;
    if (width==4 && f.q>(uint64_t(1)<<32))
      throw std::runtime_error("bounded CPU Taylor slot width");
    auto begin=std::chrono::steady_clock::now();
    // Reuse the complete-block recurrence, including its joined gather passes.
    // Low-level conversion depends on positions within a block, not its origin.
    if (width==4) {
      auto *values=static_cast<uint32_t*>(data);
      for (size_t j=0;j<words;j++)
        if (uint64_t(values[j])>=f.q) throw std::runtime_error("Taylor field value");
      liftrs::execution::taylor(values,words,*m->rows,m->split,end-first,workers,inverse!=0,first);
    } else {
      auto *values=static_cast<uint64_t*>(data);
      inputs(f,values,words);
      liftrs::execution::taylor(values,words,*m->rows,m->split,end-first,workers,inverse!=0,first);
    }
    *ns=elapsed(begin);
    return 0;
  } catch (const std::exception &e) {
    fail(error,capacity,e.what());
    return 1;
  }
}

extern "C" int liftrs_wide_matrix_taylor_degrees(const liftrs_wide_matrix *m,
    unsigned level,uint64_t *degrees,size_t available,size_t *count,char *error,size_t capacity) {
  try {
    if (!m || !degrees || !count || level>=m->dim-m->split)
      throw std::runtime_error("CPU Taylor degree owner/level");
    const auto &terms=m->rows->taylor_terms[level];
    if (available<terms.size()) throw std::runtime_error("CPU Taylor degree buffer");
    for (size_t j=0;j<terms.size();j++) degrees[j]=terms[j].degree;
    *count=terms.size();return 0;
  } catch(const std::exception &e) {fail(error,capacity,e.what());return 1;}
}
namespace {
template<class Word>
void matrix_taylor_window(const liftrs_wide_matrix *m,Word *data,size_t words,
    unsigned workers,unsigned level,bool quotient,uint64_t block,uint64_t first,uint64_t count) {
  const auto &terms=m->rows->taylor_terms[level];
  const uint64_t domain=uint64_t(1)<<m->dim,half=uint64_t(1)<<(m->split+level);
  const uint64_t minimum=terms.empty()?half:terms.front().degree,
      maximum=terms.empty()?0:terms.back().degree,
      begin=quotient?0:minimum,end=quotient?maximum:half;
  if (terms.empty() || !minimum || maximum>half/2 || block>=domain || block%(2*half) ||
      !count || first<begin || first>end || count>end-first || count>SIZE_MAX/(terms.size()+1) ||
      words!=count*(terms.size()+1) || words>SIZE_MAX/sizeof(Word))
    throw std::runtime_error("CPU Taylor packed window extent");
  const auto &field=m->rows->transform.f;
  if (sizeof(Word)==4 && field.q>(uint64_t(1)<<32)) throw std::runtime_error("CPU Taylor window slot width");
  for (size_t j=0;j<words;j++)
    if (uint64_t(data[j])>=field.q) throw std::runtime_error("CPU Taylor window field value");
  const size_t chunk=8192;
  liftrs::execution::parallel_jobs((count+chunk-1)/chunk,workers,[&](size_t job) {
    const size_t stop=std::min<uint64_t>(count,(job+1)*chunk);
    for (size_t j=job*chunk;j<stop;j++)
      data[j]=liftrs::execution::taylor_gather(data[j],terms,field,first+j,quotient,
          [&](size_t slot,size_t) {return data[(slot+1)*count+j];});
  });
}
}
extern "C" int liftrs_wide_matrix_taylor_window(const liftrs_wide_matrix *m,
    void *data,size_t words,unsigned width,unsigned workers,unsigned level,int quotient,
    uint64_t block,uint64_t first,uint64_t count,uint64_t *ns,char *error,size_t capacity) {
  try {
    if (!m || !data || !ns || !workers || workers>64 || level>=m->dim-m->split ||
        (width!=4 && width!=8) || (quotient!=0 && quotient!=1))
      throw std::runtime_error("CPU Taylor window owner/level/workers");
    const auto begin=std::chrono::steady_clock::now();
    if (width==4) matrix_taylor_window(m,static_cast<uint32_t*>(data),words,workers,level,quotient,block,first,count);
    else matrix_taylor_window(m,static_cast<uint64_t*>(data),words,workers,level,quotient,block,first,count);
    *ns=elapsed(begin);return 0;
  } catch(const std::exception &e) {fail(error,capacity,e.what());return 1;}
}

namespace {
template<class Word>
void matrix_taylor_union(const liftrs_wide_matrix *m,Word *data,size_t words,
    unsigned workers,unsigned level,bool quotient,uint64_t block,uint64_t first,uint64_t count) {
  const auto &terms=m->rows->taylor_terms[level];
  const auto layout=liftrs::execution::taylor_union(m->dim,m->split,level,terms.size(),
      [&](size_t t){return terms[t].degree;},quotient,block,first,count);
  const auto &field=m->rows->transform.f;
  if(words!=layout.words || words>SIZE_MAX/sizeof(Word) ||
      (sizeof(Word)==4 && field.q>(uint64_t(1)<<32)))
    throw std::runtime_error("CPU Taylor union payload/width");
  for(size_t j=0;j<words;j++)
    if(uint64_t(data[j])>=field.q)throw std::runtime_error("CPU Taylor union field value");
  const size_t chunk=8192;
  liftrs::execution::parallel_jobs((count+chunk-1)/chunk,workers,[&](size_t job){
    const size_t stop=std::min<uint64_t>(count,(job+1)*chunk);
    for(size_t j=job*chunk;j<stop;j++)
      data[j]=liftrs::execution::taylor_gather(data[j],terms,field,first+j,quotient,
          [&](size_t slot,size_t){return data[layout.offsets[slot]+j-layout.skips[slot]];});
  });
}
}
extern "C" int liftrs_wide_matrix_taylor_union(const liftrs_wide_matrix *m,
    void *data,size_t words,unsigned width,unsigned workers,unsigned level,int quotient,
    uint64_t block,uint64_t first,uint64_t count,uint64_t *ns,char *error,size_t capacity) {
  try {
    if(!m || !data || !ns || !workers || workers>64 || level>=m->dim-m->split ||
        (width!=4 && width!=8) || (quotient!=0 && quotient!=1))
      throw std::runtime_error("CPU Taylor union owner/level/workers");
    const auto begin=std::chrono::steady_clock::now();
    if(width==4)matrix_taylor_union(m,static_cast<uint32_t*>(data),words,workers,level,quotient,block,first,count);
    else matrix_taylor_union(m,static_cast<uint64_t*>(data),words,workers,level,quotient,block,first,count);
    *ns=elapsed(begin);return 0;
  }catch(const std::exception&e){fail(error,capacity,e.what());return 1;}
}

namespace {
template<class Word>
void matrix_pointwise(const liftrs_wide_matrix *m,Word *left,const Word *right,size_t words,unsigned workers) {
  const auto &f=m->rows->transform.f;
  if (!words || words>(uint64_t(1)<<m->dim) || words>SIZE_MAX/sizeof(Word) ||
      (sizeof(Word)==4 && f.q>(uint64_t(1)<<32)))
    throw std::runtime_error("CPU pointwise tile extent/width");
  const size_t bytes=words*sizeof(Word);
  const auto a=reinterpret_cast<uintptr_t>(left),b=reinterpret_cast<uintptr_t>(right);
  if (a>UINTPTR_MAX-bytes || b>UINTPTR_MAX-bytes || (a<b+bytes && b<a+bytes))
    throw std::runtime_error("CPU pointwise overlapping operands");
  for(size_t j=0;j<words;j++)
    if(uint64_t(left[j])>=f.q || uint64_t(right[j])>=f.q)
      throw std::runtime_error("CPU pointwise field value");
  liftrs::execution::pointwise(f,left,words,workers,8192,[&](size_t j){return right[j];});
}
}
extern "C" int liftrs_wide_matrix_pointwise(const liftrs_wide_matrix *m,
    void *left,const void *right,size_t words,unsigned width,unsigned workers,
    uint64_t *ns,char *error,size_t capacity) {
  try {
    if (!m || !left || !right || !ns || !workers || workers>64 || (width!=4 && width!=8))
      throw std::runtime_error("CPU pointwise owner/buffer/workers");
    const auto begin=std::chrono::steady_clock::now();
    if(width==4) matrix_pointwise(m,static_cast<uint32_t*>(left),static_cast<const uint32_t*>(right),words,workers);
    else matrix_pointwise(m,static_cast<uint64_t*>(left),static_cast<const uint64_t*>(right),words,workers);
    *ns=elapsed(begin);return 0;
  }catch(const std::exception &e){fail(error,capacity,e.what());return 1;}
}

extern "C" int liftrs_cpu_clmul_available() {
  return liftrs::binary_cpu::Reduction::supported()?1:0;
}
extern "C" int liftrs_wide_matrix_arithmetic(liftrs_wide_matrix *m,unsigned mode,char *error,size_t cap) {
  try {
    if(!m)throw std::runtime_error("missing CPU matrix owner");
    m->rows->transform.f.configure_arithmetic(mode);
    m->columns->transform.f.configure_arithmetic(mode);
    return 0;
  }catch(const std::exception &e){fail(error,cap,e.what());return 1;}
}
