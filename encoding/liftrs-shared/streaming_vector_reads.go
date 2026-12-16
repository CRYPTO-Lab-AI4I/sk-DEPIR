package liftrs

import "fmt"

// fileVectorBatches overlaps only disjoint vector rows, never Taylor sources or
// phase boundaries. One background reader owns private byte staging and the next
// word tile; the main goroutine alone invokes the backend and writes output.
// vectorWords limits packing/backend batches within each file tile; reads/writes
// and pending-buffer ownership keep the original file-tile granularity.
// A pending ReadAt is joined before return, including errors (no forced I/O cancel).
func fileVectorBatches[Word transposeWord](store *fileWordStore[Word], values []Word, length, total uint64, columns, inverse bool, backend fileFFTBackend[Word], ahead bool, vectorWords uint64, notice func(uint64)) error {
	if store == nil || store.stats == nil || length == 0 || uint64(len(values)) < length || total > ^uint64(0)/length || backend.Vectors == nil {
		return fmt.Errorf("file vector batch extent/callback")
	}
	capacity := uint64(len(values))
	if vectorWords == 0 {
		vectorWords = capacity
	}
	if vectorWords < length || vectorWords > capacity {
		return fmt.Errorf("vector compute batch/tile capacity")
	}
	batch := capacity / length
	// Reuse one admitted interleaving tile for every storage batch. Each callback
	// completes before reuse, including when a separate reader prefetches input.
	packed := make([]Word, min(total, vectorWords/length)*length)
	apply := func(data []Word, first, count uint64) error {
		if err := rankVectorRowsLayoutScratch(data, first, count, length, vectorWords, columns, inverse, backend.Vectors, backend.Layout, packed, nil); err != nil {
			return err
		}
		if err := store.Write(first*length, data); err != nil {
			return err
		}
		if notice != nil {
			notice(first + count)
		}
		return nil
	}
	if !ahead || batch >= total {
		for first := uint64(0); first < total; {
			count := min(batch, total-first)
			data := values[:count*length]
			if err := store.update(first*length, data, func(tile []Word) error {
				return rankVectorRowsLayoutScratch(tile, first, count, length, vectorWords, columns, inverse, backend.Vectors, backend.Layout, packed, nil)
			}); err != nil {
				return err
			}
			if notice != nil {
				notice(first + count)
			}
			first += count
		}
		return nil
	}

	current, next := values, make([]Word, len(values))
	count := min(batch, total)
	if err := store.Read(0, current[:count*length]); err != nil {
		return err
	}
	var reads fileFFTStats
	reader := fileWordStore[Word]{file: store.file, raw: make([]byte, len(store.raw)), width: store.width, stats: &reads, codec: store.codec}
	type request struct {
		offset uint64
		words  []Word
	}
	requests := make(chan request)
	results := make(chan error)
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		for job := range requests {
			err := reader.Read(job.offset, job.words)
			select {
			case results <- err:
			case <-stop:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	defer func() {
		close(stop)
		close(requests)
		<-done // No scratch/file reuse or counter merge while the reader is active.
		store.stats.ReadCalls += reads.ReadCalls
		store.stats.ReadBytes += reads.ReadBytes
	}()
	for first := uint64(0); ; {
		following := first + count
		nextCount := min(batch, total-following)
		if nextCount != 0 {
			requests <- request{following * length, next[:nextCount*length]}
		}
		if err := apply(current[:count*length], first, count); err != nil {
			return err
		}
		if nextCount == 0 {
			return nil
		}
		if err := <-results; err != nil {
			return err
		}
		current, next = next, current
		first, count = following, nextCount
	}
}
