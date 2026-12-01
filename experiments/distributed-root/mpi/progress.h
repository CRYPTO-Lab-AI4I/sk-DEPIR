#ifndef DEPIR_MPI_PROGRESS_H
#define DEPIR_MPI_PROGRESS_H
#include <stdint.h>

// A tiled operation may call MPI millions of times. Its caller reports phase
// progress; a fast transport call's completion is not useful progress logging.
// Keep periodic observations and completion only for calls lasting30s or more.
static inline int depir_chunk_progress_due(double began, double last, double now,
                                           uint64_t done, uint64_t total) {
    return now-last >= 30.0 || (done == total && now-began >= 30.0);
}
#endif
