#pragma once
#include <algorithm>
#include <array>
#include <cstddef>
#include <cstdint>
#include <stdexcept>

namespace liftrs { namespace execution {
// Immutable local snapshot geometry: Count targets followed by the sorted union
// of live source intervals. Terms/field coefficients stay in the trusted owner.
// This is public transform metadata, never a secret-dependent address schedule.
// Host validation derives it anew, before mutation; no caller map is trusted.
struct TaylorUnion {
  struct Span { uint64_t first, end, packed; };
  std::array<Span,21> spans{};
  std::array<uint64_t,21> offsets{}, skips{};
  uint64_t half=0, words=0;
  unsigned spans_count=0;
};

static_assert(sizeof(TaylorUnion)<=1024,"bounded Taylor union host map");

template<class Degree>
TaylorUnion taylor_union(unsigned dimension,unsigned split,unsigned level,
    size_t terms,Degree degree,bool quotient,uint64_t block,uint64_t first,
    uint64_t count) {
  if(dimension<2 || dimension>40 || !split || split>=dimension ||
      level>=dimension-split || !terms || terms>21 || !count)
    throw std::runtime_error("Taylor union dimensions/terms");
  TaylorUnion layout;
  const uint64_t domain=uint64_t(1)<<dimension;
  layout.half=uint64_t(1)<<(split+level);
  uint64_t minimum=layout.half, maximum=0;
  for(size_t t=0;t<terms;t++) {
    const uint64_t d=degree(t);
    if(!d || d>layout.half/2 || (t && d<=degree(t-1)))
      throw std::runtime_error("Taylor union degree order");
    minimum=std::min(minimum,d);maximum=std::max(maximum,d);
  }
  const auto begin=quotient?0:minimum, end=quotient?maximum:layout.half;
  if(block>=domain || block%(2*layout.half) || first<begin || first>end ||
      count>end-first || count>SIZE_MAX/(terms+1))
    throw std::runtime_error("Taylor union target extent");
  for(size_t t=0;t<terms;t++) {
    const uint64_t d=degree(t);
    const uint64_t skip=(!quotient && d>first)?std::min(count,d-first):0;
    const uint64_t start=block+(quotient?2*layout.half:layout.half)+first-d;
    const uint64_t stop=std::min(start+count,block+2*layout.half);
    layout.skips[t]=skip;
    if(start+skip<stop)
      layout.spans[layout.spans_count++]={start+skip,stop,0};
  }
  std::sort(layout.spans.begin(),layout.spans.begin()+layout.spans_count,
      [](const TaylorUnion::Span&a,const TaylorUnion::Span&b){return a.first<b.first;});
  unsigned used=0;
  for(unsigned j=0;j<layout.spans_count;j++) {
    const auto span=layout.spans[j];
    if(used && span.first<=layout.spans[used-1].end)
      layout.spans[used-1].end=std::max(layout.spans[used-1].end,span.end);
    else layout.spans[used++]=span;
  }
  layout.spans_count=used;layout.words=count;
  for(unsigned j=0;j<used;j++) {
    auto&span=layout.spans[j];span.packed=layout.words;
    layout.words+=span.end-span.first;
  }
  for(size_t t=0;t<terms;t++) {
    const uint64_t start=block+(quotient?2*layout.half:layout.half)+first-degree(t)+layout.skips[t];
    for(unsigned j=0;j<used;j++) {
      const auto&span=layout.spans[j];
      if(start>=span.first && start<span.end) {
        layout.offsets[t]=span.packed+start-span.first;break;
      }
    }
  }
  return layout;
}
} } // namespace liftrs::execution
