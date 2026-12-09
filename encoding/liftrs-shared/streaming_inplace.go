package liftrs

import (
	"fmt"
	"io"
)

// transposeFileInPlace only moves slot bytes. The private region must already
// be admitted; square tile pairs are read before overwriting either destination.
// A 2:1 rectangle transposes two squares and shuffles whole rows (inverse order
// for a 1:2 rectangle). This adds one full read/write, never another FFT.
// Failure leaves private work partial and must not be used as a checkpoint.
func transposeFileInPlace(p fileTransposePlan, region fileRegion, notice func(uint64, uint64)) (fileTransposeStats, error) {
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
	read := func(raw []byte, offset uint64) error {
		n, e := region.ReadAt(raw, int64(offset))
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
	write := func(raw []byte, offset uint64) error {
		n, e := region.WriteAt(raw, int64(offset))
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
		for leader := uint64(0); leader < 2*c; leader++ {
			if seen[leader] {
				continue
			}
			current := leader
			if e := read(carry, current*c*p.Width); e != nil {
				return e
			}
			for {
				target := (current%c)*2 + current/c
				if inverse {
					target = (current%2)*c + current/2
				}
				if target != leader {
					if e := read(next, target*c*p.Width); e != nil {
						return e
					}
				}
				if e := write(carry, target*c*p.Width); e != nil {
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
		load := func(raw []byte, base, r, col uint64) error {
			if edge == c {
				return read(raw, base*p.Width)
			} // One contiguous square, not c separate row reads.
			for j := uint64(0); j < edge; j++ {
				if e := read(raw[j*edge*p.Width:(j+1)*edge*p.Width], (base+(r+j)*c+col)*p.Width); e != nil {
					return e
				}
			}
			return nil
		}
		save := func(raw []byte, base, r, col uint64) error {
			if edge == c {
				return write(raw, base*p.Width)
			}
			for j := uint64(0); j < edge; j++ {
				if e := write(raw[j*edge*p.Width:(j+1)*edge*p.Width], (base+(r+j)*c+col)*p.Width); e != nil {
					return e
				}
			}
			return nil
		}
		local := func(raw []byte) {
			for r := uint64(0); r < edge; r++ {
				for col := r + 1; col < edge; col++ {
					x, y := (r*edge+col)*p.Width, (col*edge+r)*p.Width
					for j := uint64(0); j < p.Width; j++ {
						raw[x+j], raw[y+j] = raw[y+j], raw[x+j]
					}
				}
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
