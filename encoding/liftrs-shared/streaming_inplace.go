package liftrs

import (
	"encoding/binary"
	"fmt"
	"io"
	"time"
)

// transposeFileInPlace only moves slot bytes. The private region must already
// be admitted; square tile pairs are read before overwriting either destination.
// A 2:1 rectangle transposes two squares and shuffles whole rows (inverse order
// for a 1:2 rectangle). This adds one full read/write, never another FFT.
// Failure leaves private work partial and must not be used as a checkpoint.
func transposeFileInPlace(p fileTransposePlan, region fileRegion, notice func(uint64, uint64)) (fileTransposeStats, error) {
	return transposeFileInPlaceObserved(p, region, notice, false)
}

// Observation is opt-in for bounded diagnostics. Read/write clocks include the
// region's conversion, allocation and backing I/O; layout clocks include only
// local tile swaps. These clocks are disjoint, excluding setup/shuffle indexing
// and final fsync. Ordinary CPU/GPU encoding calls the untimed wrapper above.
func transposeFileInPlaceObserved(p fileTransposePlan, region fileRegion, notice func(uint64, uint64), observed bool) (fileTransposeStats, error) {
	return transposeFileInPlaceReaders(p, region, notice, observed, 0)
}

// Readers is explicit and already admitted by the enclosing FFT plan. Serial
// entry points above preserve their previous allocation and ordering behavior.
func transposeFileInPlaceReaders(p fileTransposePlan, region fileRegion, notice func(uint64, uint64), observed bool, readers int) (fileTransposeStats, error) {
	if readers < 0 || readers > 16 {
		return fileTransposeStats{}, fmt.Errorf("transpose readers count")
	}

	var stats fileTransposeStats
	checked, err := newFileTransposePlan(p.Rows, p.Columns, p.Width, p.TileRows, p.TileColumns, p.BufferBytes)
	if err != nil || checked != p || region.bytes != p.Bytes {
		return stats, fmt.Errorf("in-place transpose plan/region")
	}
	if err = validateFileRegion(region); err != nil {
		return stats, err
	}
	c := min(p.Rows, p.Columns)
	edge := min(p.TileRows, p.TileColumns)
	if (p.Rows != p.Columns && max(p.Rows, p.Columns) != 2*c) || c%edge != 0 {
		return stats, fmt.Errorf("in-place square/2:1 tiled shape")
	}
	read := func(raw []byte, offset uint64, conversion []byte) error {
		var began time.Time
		if observed {
			began = time.Now()
		}
		n, e := readTransposeBytes(region, raw, offset, conversion)
		if observed {
			stats.Read += time.Since(began)
		}
		stats.ReadCalls++
		stats.ReadBytes += storedTransferBytes(region, n)
		if n != len(raw) || (e != nil && e != io.EOF) {
			if e == nil {
				e = io.ErrUnexpectedEOF
			}
			return e
		}
		return nil
	}
	write := func(raw []byte, offset uint64, conversion []byte) error {
		var began time.Time
		if observed {
			began = time.Now()
		}
		var n int
		var e error
		if conversion != nil {
			n, e = region.writeFieldsBuffer(raw, int64(offset), conversion)
		} else {
			n, e = region.WriteAt(raw, int64(offset))
		}
		if observed {
			stats.Write += time.Since(began)
		}
		stats.WriteCalls++
		stats.WriteBytes += storedTransferBytes(region, n)
		if n != len(raw) && e == nil {
			e = io.ErrShortWrite
		}
		return e
	}
	passes := uint64(1)
	if p.Rows != p.Columns {
		passes = 2
	}
	total, done := passes*p.Rows*p.Columns, uint64(0)
	notify := func(n uint64) {
		done += n
		if notice != nil {
			notice(done, total)
		}
	}
	if notice != nil {
		notice(0, total)
	}
	// The shuffle index is per row, not per field element. Two row buffers fit
	// the already admitted two transpose tiles; flags are separately planned.
	shuffle := func(inverse bool) error {
		seen := make([]bool, 2*c)
		carry, next := make([]byte, c*p.Width), make([]byte, c*p.Width)
		conversion := transposeFieldScratch(region, c*p.Width)
		for leader := uint64(0); leader < 2*c; leader++ {
			if seen[leader] {
				continue
			}
			current := leader
			if e := read(carry, current*c*p.Width, conversion); e != nil {
				return e
			}
			for {
				target := (current%c)*2 + current/c
				if inverse {
					target = (current%2)*c + current/2
				}
				if target != leader {
					if e := read(next, target*c*p.Width, conversion); e != nil {
						return e
					}
				}
				if e := write(carry, target*c*p.Width, conversion); e != nil {
					return e
				}
				seen[current] = true
				notify(c)
				if target == leader {
					break
				}
				current = target
				carry, next = next, carry
			}
		}
		return nil
	}
	if p.Rows < p.Columns {
		if err = shuffle(true); err != nil {
			return stats, err
		}
	}
	// Limit lifetime of paired tiles before allocating shuffle row buffers.
	err = func() error {
		a, b := make([]byte, edge*edge*p.Width), make([]byte, edge*edge*p.Width)
		transfer := edge * p.Width
		if edge == c {
			transfer = edge * edge * p.Width
		}
		conversion := transposeFieldScratch(region, transfer)
		var pool *transposeReadPool
		if readers > 1 && edge < c {
			pool = newTransposeReadPool(region, edge, p.Width, readers)
			defer pool.close()
		}
		load := func(raw []byte, base, r, col uint64) error {
			if edge == c {
				return read(raw, base*p.Width, conversion)
			} // One contiguous square, not c separate row reads.
			if pool != nil {
				var began time.Time
				if observed {
					began = time.Now()
				}
				got, e := pool.read(raw, (base+r*c+col)*p.Width, c*p.Width, p.Width)
				if observed {
					stats.Read += time.Since(began)
				}
				stats.ReadCalls += got.ReadCalls
				stats.ReadBytes += got.ReadBytes
				return e
			}
			for j := uint64(0); j < edge; j++ {
				if e := read(raw[j*edge*p.Width:(j+1)*edge*p.Width], (base+(r+j)*c+col)*p.Width, conversion); e != nil {
					return e
				}
			}
			return nil
		}
		save := func(raw []byte, base, r, col uint64) error {
			if edge == c {
				return write(raw, base*p.Width, conversion)
			}
			for j := uint64(0); j < edge; j++ {
				if e := write(raw[j*edge*p.Width:(j+1)*edge*p.Width], (base+(r+j)*c+col)*p.Width, conversion); e != nil {
					return e
				}
			}
			return nil
		}
		local := func(raw []byte) {
			var began time.Time
			if observed {
				began = time.Now()
			}
			transposeSquareSlots(raw, edge, p.Width)
			if observed {
				stats.Layout += time.Since(began)
			}
		}

		squares := uint64(1)
		if p.Rows != p.Columns {
			squares = 2
		}
		for half := uint64(0); half < squares; half++ {
			base := half * c * c
			for r := uint64(0); r < c; r += edge {
				for col := r; col < c; col += edge {
					if e := load(a, base, r, col); e != nil {
						return e
					}
					if r != col {
						if e := load(b, base, col, r); e != nil {
							return e
						}
					}
					local(a)
					if e := save(a, base, col, r); e != nil {
						return e
					}
					count := edge * edge
					if r != col {
						local(b)
						if e := save(b, base, r, col); e != nil {
							return e
						}
						count *= 2
					}
					stats.Tiles++
					notify(count)
				}
			}
		}
		return nil
	}()
	if err != nil {
		return stats, err
	}
	if p.Rows > p.Columns {
		err = shuffle(false)
	}
	return stats, err
}

// transposeSquareSlots moves the already admitted tile in place. Small blocks
// keep both sides of each swap in cache; whole-slot loads/stores avoid an inner
// byte loop. Width is the logical four/eight-byte slot, even when fileRegion
// serializes a narrower field. Bytes are preserved, not reinterpreted as fields.
// The caller validates edge/width/extent; no extra tile, allocation or I/O occurs.
func transposeSquareSlots(raw []byte, edge, width uint64) {
	const block = uint64(32)
	for r0 := uint64(0); r0 < edge; r0 += block {
		for c0 := r0; c0 < edge; c0 += block {
			for r := r0; r < min(edge, r0+block); r++ {
				for c := max(c0, r+1); c < min(edge, c0+block); c++ {
					x, y := (r*edge+c)*width, (c*edge+r)*width
					if width == 4 {
						a, b := binary.LittleEndian.Uint32(raw[x:x+4]), binary.LittleEndian.Uint32(raw[y:y+4])
						binary.LittleEndian.PutUint32(raw[x:x+4], b)
						binary.LittleEndian.PutUint32(raw[y:y+4], a)
					} else {
						a, b := binary.LittleEndian.Uint64(raw[x:x+8]), binary.LittleEndian.Uint64(raw[y:y+8])
						binary.LittleEndian.PutUint64(raw[x:x+8], b)
						binary.LittleEndian.PutUint64(raw[y:y+8], a)
					}
				}
			}
		}
	}
}

// Keep conversion storage inside each tile/shuffle lifetime. Its size equals the
// largest transfer that previously allocated a temporary buffer on every call;
// it does not add another tile or retain tile staging through the row shuffle.
// A native workspace already serves native byte views without this conversion.
func transposeFieldScratch(region fileRegion, nativeBytes uint64) []byte {
	if region.fieldBits == 0 || region.native != nil {
		return nil
	}
	return make([]byte, region.storedBytes(nativeBytes))
}
