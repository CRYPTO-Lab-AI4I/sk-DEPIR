// Exercise the exact host gate used by the CUDA executor, without a GPU.
#include "../../encoding/liftrs-cpp/progress.hpp"
#include <cassert>
#include <thread>
#include <vector>
int main() {
    liftrs::execution::ProgressEventGate gate;
    assert(gate.accept("started",0,0));
    for (int i=0;i<1000000;i++) {
        assert(!gate.accept("started",0,1));
        assert(!gate.accept("completed",1,2));
    }
    assert(!gate.accept("progress",29999,29999));
    assert(gate.accept("progress",30000,30000));
    assert(gate.accept("failed",1,30001));
    assert(gate.accept("completed",31000,31000));
    liftrs::execution::ProgressEventGate concurrent;
    std::atomic<int> accepted{0};
    std::vector<std::thread> threads;
    for (int i=0;i<8;i++) threads.emplace_back([&]{if(concurrent.accept("started",0,0))accepted++;});
    for(auto &t:threads)t.join();
    assert(accepted==1);
}
