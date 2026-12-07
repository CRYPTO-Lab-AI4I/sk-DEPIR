// Bounded component comparison: shared device kernels vs independent native
// polynomial arithmetic, including affine coordinates above2^32. No full grid.
#include "../../encoding/liftrs-cuda/preparation.cu"
#include <fstream>
#include <iostream>
#include <random>
#include <sys/resource.h>
#include <thread>
#include <condition_variable>

using Clock = std::chrono::steady_clock;
void require(bool ok,const char *why) { if(!ok) throw std::runtime_error(why); }
struct Reader {
  std::ifstream stream;
  explicit Reader(const char *path):stream(path,std::ios::binary) {require(bool(stream),"field fixture open");}
  template<class T> T get() {
    T value=0; for(unsigned j=0;j<sizeof(T);j++) {char c;require(bool(stream.get(c)),"field fixture truncated");value|=T(static_cast<unsigned char>(c))<<(8*j);} return value;
  }
  std::vector<uint32_t> table(size_t expected) {
    require(get<uint32_t>()==expected,"field table extent");std::vector<uint32_t> out(expected);
    for(auto &v:out)v=get<uint32_t>();return out;
  }
};
struct Field {
  unsigned s;uint32_t poly,delta;uint64_t omega;std::vector<uint32_t> logs,powers;
  explicit Field(Reader &r) {
    s=r.get<uint32_t>();require(s==4||s==16||s==18,"field degree");
    poly=r.get<uint32_t>();delta=r.get<uint32_t>();omega=r.get<uint64_t>();
    logs=r.table(size_t(1)<<s);powers=r.table(2*((size_t(1)<<s)-1));
  }
};
// Job-side resource heartbeat; forward progress comes from joined native levels.
struct Watch {
  std::mutex mutex;std::condition_variable wake;bool stop=false;std::thread thread;
  Watch():thread([this]{std::unique_lock<std::mutex> lock(mutex);
    while(!wake.wait_for(lock,std::chrono::seconds(30),[&]{return stop;})) {
      rusage u{};if(getrusage(RUSAGE_SELF,&u)||u.ru_maxrss>=(2ll<<20))std::_Exit(98);
      liftrs::execution::progress_record("gpu-vector-case","resource-observation","heartbeat-no-new-work",0,0,0,"see joined level/vector events");
    }
  }){}
  ~Watch(){{std::lock_guard<std::mutex> lock(mutex);stop=true;}wake.notify_one();thread.join();}
};
template<class Word> uint64_t fingerprint(const std::vector<Word>&v) {
  // Diagnostic value only; correctness uses full vector equality below.
  uint64_t h=1469598103934665603ull;for(auto x:v)for(unsigned b=0;b<sizeof(Word);b++){h^=(x>>(8*b))&255;h*=1099511628211ull;}return h;
}
template<class Word> void cases(const Field &f,bool small) {
  const std::vector<unsigned> dims=f.s==4?std::vector<unsigned>{4,5,8}:
      (small?std::vector<unsigned>{8,9}:std::vector<unsigned>{12,2*f.s});
  for(unsigned dim:dims)for(bool columns:{false,true}) {
    const size_t domain=size_t(1)<<dim,split=dim/2;
    const size_t length=size_t(1)<<(columns?dim-split:split),jobs=domain/length;
    const size_t count=std::min<size_t>(4,jobs),first=jobs-count,words=count*length;
    const uint64_t cap=512ull<<20;
    int device=0;
    const auto setup_begin=Clock::now();
    Resident<Word> engine(f.s,f.poly,f.delta,f.omega,f.logs.data(),f.logs.size(),f.powers.data(),f.powers.size(),&device,1,domain,cap);
    VectorStage<Word> stage(engine,domain,words);
    const double setup=std::chrono::duration<double>(Clock::now()-setup_begin).count();
    auto cpu=liftrs::preparation::build_matrix<liftrs::MatrixPlan<Word>>(f.s,f.poly,f.delta,dim,split);
    auto &plan=columns?cpu->columns->transform:cpu->rows->transform;
    std::vector<Word> input(words),expected(words),actual(words);
    std::mt19937_64 random(209000+f.s+dim+columns);
    for(size_t j=0;j<count;j++) {
      std::vector<Word> values(length);
      const bool sparse=dim==2*f.s&&dim>16;
      for(size_t k=0;k<(sparse?4:length);k++)values[k]=Word(random()&((uint64_t(1)<<(2*f.s))-1));
      for(size_t k=0;k<length;k++)input[k*count+j]=values[k];
      const Word origin=columns?Word(0):Word((first+j)*length);
      if(sparse) {
        // Degree-three Horner at every coordinate independently validates high
        // origins without constructing a huge reference transform domain.
        for(size_t k=0;k<length;k++) {
          Word point=origin;for(size_t bit=0;bit<plan.basis.size();bit++)if((k>>bit)&1)point^=plan.basis[bit];
          Word out=0;for(size_t degree=4;degree--;)out=plan.f.mul(out,point)^values[degree];
          expected[k*count+j]=out;
        }
      } else {
        plan.apply(values.data(),length,false,origin);
        for(size_t k=0;k<length;k++)expected[k*count+j]=values[k];
      }
    }
    double legacy=0,parallel=0;
    uint64_t original_owned=0,parallel_owned=0;
    for(bool use_parallel:{false,true}) {
      // Small sanitized cases exercise both variants; no inference from silence.
      const auto began=Clock::now();
      stage.upload(input.data(),words);
      if(use_parallel)stage.apply_parallel(columns,false,first,count);else stage.apply(columns,false,first,count);
      stage.download(actual.data(),words);
      const double seconds=std::chrono::duration<double>(Clock::now()-began).count();
      require(actual==expected,"forward differs from independent CPU oracle");
      if(use_parallel){parallel=seconds;parallel_owned=engine.owned();}
      else{legacy=seconds;original_owned=engine.owned();}
      if(use_parallel)stage.apply_parallel(columns,true,first,count);else stage.apply(columns,true,first,count);
      stage.download(actual.data(),words);require(actual==input,"inverse recovery mismatch");
      bool rejected=false;try{stage.apply_parallel(columns,false,jobs,count);}catch(const std::exception&){rejected=true;}
      require(rejected,"invalid global origin accepted");
      stage.download(actual.data(),words);require(actual==input,"invalid request changed tile");
      // Every32-bit pattern is canonical at s16; no out-of-range value exists.
      if (2*f.s<8*sizeof(Word)) {
        auto invalid=input;invalid[0]=Word(uint64_t(1)<<(2*f.s));rejected=false;
        try{stage.upload(invalid.data(),words);}catch(const std::exception&){rejected=true;}
        require(rejected,"invalid field value accepted");
      }
    }
    require(parallel_owned==original_owned+words*sizeof(Word),"extra tile allocation ledger");
    require(parallel_owned<=cap,"owned device cap exceeded");
    // Exercise exported optional32/64 ABI through its common dispatch as well.
    void *handle=nullptr;char error[512];
    require(!pg_create(f.s,f.poly,f.delta,f.omega,f.logs.data(),f.logs.size(),f.powers.data(),f.powers.size(),&device,1,domain,cap,&handle,error,sizeof(error)),"exported engine create");
    actual=input;
    const int status=pg_vector_stage_parallel(handle,actual.data(),words,sizeof(Word),domain,words,columns,0,first,count,error,sizeof(error));
    const uint64_t aggregate=engine.owned()+pg_owned_bytes(handle);
    pg_destroy(handle);require(!status,"exported parallel ABI error");require(actual==expected,"exported parallel ABI mismatch");
    require(aggregate<=cap,"aggregate comparison owned cap");
    std::cout<<"{\"event\":\"verified\",\"s\":"<<f.s<<",\"dimension\":"<<dim
      <<",\"columns\":"<<(columns?"true":"false")<<",\"first\":"<<first<<",\"vectors\":"<<count
      <<",\"length\":"<<length<<",\"word_bytes\":"<<sizeof(Word)<<",\"setup_seconds\":"<<setup
      <<",\"legacy_complete_seconds\":"<<legacy<<",\"parallel_complete_seconds\":"<<parallel
      <<",\"original_owned_bytes\":"<<original_owned<<",\"parallel_owned_bytes\":"<<parallel_owned
      <<",\"roundtrip_bytes\":"<<2*words*sizeof(Word)<<",\"fingerprint\":"<<fingerprint(expected)
      <<",\"full_oracle_match\":true,\"inverse_matches\":true}"<<std::endl;
  }
}
int main(int argc,char **argv) {
  try {
    require(argc==2||argc==3,"usage: check fields.bin [small]");Watch watch;
    Reader r(argv[1]);require(r.get<uint32_t>()==3,"field count");
    for(unsigned j=0;j<3;j++){Field f(r);if(f.s<=16)cases<uint32_t>(f,argc==3);else cases<uint64_t>(f,argc==3);}
    std::cout<<"{\"event\":\"passed\",\"cases\":14}"<<std::endl;return 0;
  }catch(const std::exception&e){std::cerr<<"{\"event\":\"failed\",\"error\":\""<<e.what()<<"\"}"<<std::endl;return 1;}
}
