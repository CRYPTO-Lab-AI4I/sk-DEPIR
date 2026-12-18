package liftrs

import (
	"fmt"
	"io"
	"sync"
)

// transposeReaderBytes admits both bounded queues, conversion staging and a
// conservative per-reader metadata/stack reserve. Runtime/GC/OS headroom remains
// separate; this is not a hard RSS bound. Contiguous squares use one read.
func transposeReaderBytes(rows, columns, edge, width uint64, fieldBits, readers int) uint64 {
	edge = min(edge, rows, columns)
	if readers <= 1 || edge == min(rows, columns) {
		return 0
	}
	active := min(uint64(readers), edge)
	stored := width
	if fieldBits != 0 {
		stored = uint64((fieldBits + 7) / 8)
	}
	return active*edge*stored + 64*edge + active*(16<<10)
}

type transposeReadJob struct {
	data   []byte
	offset uint64
}
type transposeReadResult struct {
	n, want int
	err     error
}

// One pool belongs to one tile phase. ReaderAt destinations are disjoint rows;
// workers own conversion staging and never update shared counters. The caller
// drains a complete batch before transposing or writing either paired tile.
// Buffered queues and a join on close prevent failed readers stranding a sender.
type transposeReadPool struct {
	region  fileRegion
	edge    uint64
	jobs    chan transposeReadJob
	results chan transposeReadResult
	workers sync.WaitGroup
}

func newTransposeReadPool(region fileRegion, edge, width uint64, readers int) *transposeReadPool {
	p := &transposeReadPool{region: region, edge: edge, jobs: make(chan transposeReadJob, edge), results: make(chan transposeReadResult, edge)}
	for n := 0; n < min(readers, int(edge)); n++ {
		p.workers.Add(1)
		go func() {
			defer p.workers.Done()
			conversion := transposeFieldScratch(region, edge*width)
			for job := range p.jobs {
				n, err := readTransposeBytes(region, job.data, job.offset, conversion)
				p.results <- transposeReadResult{n, len(job.data), err}
			}
		}()
	}
	return p
}

func (p *transposeReadPool) close() { close(p.jobs); p.workers.Wait() }

func (p *transposeReadPool) read(data []byte, first, stride, width uint64) (fileTransposeStats, error) {
	var stats fileTransposeStats
	if uint64(len(data)) != p.edge*p.edge*width {
		return stats, fmt.Errorf("transpose reader tile extent")
	}
	for row := uint64(0); row < p.edge; row++ {
		p.jobs <- transposeReadJob{data[row*p.edge*width : (row+1)*p.edge*width], first + row*stride}
	}
	var failure error
	for row := uint64(0); row < p.edge; row++ {
		result := <-p.results
		stats.ReadCalls++
		stats.ReadBytes += storedTransferBytes(p.region, result.n)
		err := result.err
		if result.n != result.want && err == nil {
			err = io.ErrUnexpectedEOF
		}
		if err == io.EOF && result.n == result.want {
			err = nil
		}
		if failure == nil {
			failure = err
		}
	}
	return stats, failure
}

// Serial and concurrent rows share the same conversion/view selection.
func readTransposeBytes(region fileRegion, data []byte, offset uint64, conversion []byte) (int, error) {
	if conversion != nil {
		return region.readFieldsBuffer(data, int64(offset), conversion)
	}
	return region.ReadAt(data, int64(offset))
}
