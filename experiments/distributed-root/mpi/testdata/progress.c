#include "progress.h"
#include <assert.h>
int main(void) {
    // Regression: millions of fast4096-word transfers split into1024-word
    // chunks must not produce millions of completion records.
    for (int i=0;i<1000000;i++)
        assert(!depir_chunk_progress_due(i, i, i+0.001, 4096, 4096));
    assert(!depir_chunk_progress_due(0,0,29.999,1024,4096));
    assert(depir_chunk_progress_due(0,0,30,1024,4096));
    assert(!depir_chunk_progress_due(0,30,59.999,2048,4096));
    assert(depir_chunk_progress_due(0,30,60,2048,4096));
    assert(depir_chunk_progress_due(0,60,61,4096,4096));
    // Even a single blocked chunk gets a meaningful long-call completion.
    assert(depir_chunk_progress_due(0,0,31,1024,1024));
    return 0;
}
