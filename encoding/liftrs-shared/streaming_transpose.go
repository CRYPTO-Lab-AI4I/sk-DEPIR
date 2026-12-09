package liftrs

import (
	"fmt"
	"io"
	"math"
	"os"
	"time"
)

// fileTransposePlan describes a byte-preserving out-of-place transpose. Width
// is canonical extension-slot width, not packed s-bit record width. Construction
// allocates no payload. Two equal byte tiles are the complete payload workspace;
// caller/runtime/file-cache memory and file extents must be admitted separately.
type fileTransposePlan struct {
	Rows, Columns, Width, TileRows, TileColumns          uint64
	Bytes, TileBytes, BufferBytes, ReadCalls, WriteCalls uint64
}

func newFileTransposePlan(rows, columns, width, tileRows, tileColumns, hostLimit uint64) (fileTransposePlan, error) {
	var p fileTransposePlan
	if rows == 0 || columns == 0 || (width != 4 && width != 8) || tileRows == 0 || tileColumns == 0 || tileRows > rows || tileColumns > columns || rows > math.MaxInt64/width/columns {
		return p, fmt.Errorf("file transpose shape/slot width/offset overflow")
	}
	tileBytes := tileRows * tileColumns * width // Bounded by admitted file extent above.
	if tileBytes > uint64(^uint(0)>>1)/2 || 2*tileBytes > hostLimit {
		return p, fmt.Errorf("file transpose buffer cap/platform width")
	}
	readCalls := rows * ((columns + tileColumns - 1) / tileColumns)
	writeCalls := columns * ((rows + tileRows - 1) / tileRows)
	// Whole rows occupy adjacent bytes; one I/O spans the existing tile.
	if tileColumns == columns {
		readCalls = (rows + tileRows - 1) / tileRows
	}
	if tileRows == rows {
		writeCalls = (columns + tileColumns - 1) / tileColumns
	}
	return fileTransposePlan{
		Rows: rows, Columns: columns, Width: width, TileRows: tileRows, TileColumns: tileColumns,
		Bytes: rows * columns * width, TileBytes: tileBytes, BufferBytes: 2 * tileBytes,
		ReadCalls:  readCalls,
		WriteCalls: writeCalls,
	}, nil
}

// fileTransposeStats counts logical ReaderAt/WriterAt calls, not physical disk
// requests. Sync/close, setup, allocation and later verification are excluded
// from phase clocks and must be included in the caller's complete latency.
type fileTransposeStats struct {
	ReadCalls, WriteCalls, ReadBytes, WriteBytes, Tiles uint64
	Read, Layout, Write                                 time.Duration
}

// transposeWordFile preserves slot bytes and does not interpret field values.
// Source data must already have the required provenance/field checks. Source
// and destination must be disjoint backing stores; real files are checked for
// inode aliases/truncation before writes. Other ReaderAt/WriterAt implementations
// must enforce that contract themselves. Errors can leave private output partial;
// this function never publishes it or claims an in-place restart checkpoint.
// The same storage stage serves both CPU and optional GPU transform schedules.
func transposeWordFile(p fileTransposePlan, source io.ReaderAt, destination io.WriterAt, notice func(uint64, uint64)) (fileTransposeStats, error) {
	var stats fileTransposeStats
	checked, err := newFileTransposePlan(p.Rows, p.Columns, p.Width, p.TileRows, p.TileColumns, p.BufferBytes)
	if err != nil || p != checked || source == nil || destination == nil {
		return stats, fmt.Errorf("file transpose plan/input/output")
	}
	if file, ok := source.(*os.File); ok {
		info, err := file.Stat()
		if err != nil {
			return stats, err
		}
		if info.Size() < int64(p.Bytes) {
			return stats, io.ErrUnexpectedEOF
		}
		if out, ok := destination.(*os.File); ok {
			other, err := out.Stat()
			if err != nil {
				return stats, err
			}
			if os.SameFile(info, other) {
				return stats, fmt.Errorf("file transpose aliases input")
			}
		}
	}
	input, output := make([]byte, int(p.TileBytes)), make([]byte, int(p.TileBytes))
	var done uint64
	if notice != nil {
		notice(0, p.Rows*p.Columns)
	}
	for firstRow := uint64(0); firstRow < p.Rows; firstRow += p.TileRows {
		rows := min(p.TileRows, p.Rows-firstRow)
		for firstColumn := uint64(0); firstColumn < p.Columns; firstColumn += p.TileColumns {
			columns := min(p.TileColumns, p.Columns-firstColumn)
			began := time.Now()
			readRows := uint64(1)
			if columns == p.Columns {
				readRows = rows
			}
			for row := uint64(0); row < rows; row += readRows {
				begin := row * columns * p.Width
				segment := input[begin : begin+readRows*columns*p.Width]
				offset := ((firstRow+row)*p.Columns + firstColumn) * p.Width
				n, err := source.ReadAt(segment, int64(offset))
				stats.ReadCalls++
				stats.ReadBytes += storedTransferBytes(source, n)
				if n != len(segment) || (err != nil && err != io.EOF) {
					stats.Read += time.Since(began)
					if err == nil {
						err = io.ErrUnexpectedEOF
					}
					return stats, fmt.Errorf("transpose read at byte %d: %w", offset, err)
				}
			}
			stats.Read += time.Since(began)
			began = time.Now()
			// Small cache blocks bound source/destination strides; no extra
			// local array, decode/re-encode pass or domain-sized index map.
			const block = uint64(32)
			for r := uint64(0); r < rows; r += block {
				for c := uint64(0); c < columns; c += block {
					for row := r; row < min(rows, r+block); row++ {
						for column := c; column < min(columns, c+block); column++ {
							a, b := (row*columns+column)*p.Width, (column*rows+row)*p.Width
							copy(output[b:b+p.Width], input[a:a+p.Width])
						}
					}
				}
			}
			stats.Layout += time.Since(began)
			began = time.Now()
			writeColumns := uint64(1)
			if rows == p.Rows {
				writeColumns = columns
			}
			for column := uint64(0); column < columns; column += writeColumns {
				begin := column * rows * p.Width
				segment := output[begin : begin+writeColumns*rows*p.Width]
				offset := ((firstColumn+column)*p.Rows + firstRow) * p.Width
				n, err := destination.WriteAt(segment, int64(offset))
				stats.WriteCalls++
				stats.WriteBytes += storedTransferBytes(destination, n)
				if err != nil || n != len(segment) {
					stats.Write += time.Since(began)
					if err == nil {
						err = io.ErrShortWrite
					}
					return stats, fmt.Errorf("transpose write at byte %d: %w", offset, err)
				}
			}
			stats.Write += time.Since(began)
			stats.Tiles++
			done += rows * columns
			if notice != nil {
				notice(done, p.Rows*p.Columns)
			}
		}
	}
	return stats, nil
}
