package liftrs

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestStreamingFieldConversionBuffer(t *testing.T) {
	for _, bits := range []int{6, 14, 32, 34, 36} {
		layout, err := newFieldByteLayout(bits)
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(t.TempDir(), "fields"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		size := 4 * layout.stored
		if err = f.Truncate(int64(size)); err != nil {
			t.Fatal(err)
		}
		region, err := newFieldRegion(f, 0, 4*layout.native, bits)
		if err != nil {
			t.Fatal(err)
		}
		values := make([]byte, 4*layout.native)
		for j := uint64(0); j < 4; j++ {
			if layout.native == 4 {
				binary.LittleEndian.PutUint32(values[j*layout.native:], uint32(j*3+1))
			} else {
				binary.LittleEndian.PutUint64(values[j*layout.native:], j*3+1)
			}
		}
		staging := bytes.Repeat([]byte{0xff}, int(size+7))
		if n, e := region.writeFieldsBuffer(values, 0, staging); e != nil || n != len(values) {
			t.Fatal(n, e)
		}
		got := make([]byte, len(values))
		if n, e := region.readFieldsBuffer(got, 0, staging); e != nil || n != len(values) || !bytes.Equal(got, values) {
			t.Fatal(n, e)
		}
		if _, e := region.readFieldsBuffer(got, 0, staging[:size-1]); e == nil {
			t.Fatal("short read staging")
		}
		if _, e := region.writeFieldsBuffer(values, 0, staging[:size-1]); e == nil {
			t.Fatal("short write staging")
		}
		if _, e := region.readFieldsBuffer(got, -1, staging); e == nil {
			t.Fatal("negative read")
		}
		if _, e := region.writeFieldsBuffer(values, 1, staging); e == nil {
			t.Fatal("unaligned or out of extent")
		}
		if layout.stored < layout.native {
			before, e := os.ReadFile(f.Name())
			if e != nil {
				t.Fatal(e)
			}
			bad := bytes.Clone(values)
			if layout.native == 4 {
				binary.LittleEndian.PutUint32(bad[len(bad)-4:], uint32(1)<<uint(bits))
			} else {
				binary.LittleEndian.PutUint64(bad[len(bad)-8:], uint64(1)<<uint(bits))
			}
			if n, e := region.writeFieldsBuffer(bad, 0, staging); e == nil || n != 0 {
				t.Fatal("invalid field accepted")
			}
			after, e := os.ReadFile(f.Name())
			if e != nil || !bytes.Equal(before, after) {
				t.Fatal("invalid field mutated backing", e)
			}
			if _, e = f.WriteAt([]byte{0x80}, int64(layout.stored-1)); e != nil {
				t.Fatal(e)
			}
			if n, e := region.readFieldsBuffer(got, 0, staging); e == nil || n != 0 {
				t.Fatal("nonzero padding accepted")
			}
		}
	}
}

// Compact tile staging and row-shuffle staging have independent lifetimes.
// Include a whole-square tile (one contiguous transfer) and a narrow row tile.
func TestStreamingBufferedTranspose(t *testing.T) {
	for _, edge := range []uint64{16, 32} {
		for _, shape := range [][2]uint64{{32, 32}, {32, 64}} {
			profileTransposeStorage(t, t.TempDir(), shape[0], shape[1], edge, 36, 16, []bool{false, true})
		}
	}

}
