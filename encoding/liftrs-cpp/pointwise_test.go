//go:build liftrs_cpp && cgo

package liftrscpp

import (
	"reflect"
	"testing"
)

func TestBoundedCPUPointwise(t *testing.T) {
	for _, s := range []int{4, 16, 17, 18, 20} {
		poly, f := wideTestField(t, s)
		m, err := NewWideMatrix(s, poly, 8, 4)
		if err != nil {
			t.Fatal(err)
		}
		left, right, want := make([]uint64, 173), make([]uint64, 173), make([]uint64, 173)
		mask := uint64(1)<<uint(2*s) - 1
		for j := range left {
			left[j] = uint64(j+1) * 0x9e3779b97f4a7c15 & mask
			right[j] = uint64(j+3) * 0x517cc1b727220a95 & mask
			// Force zero/one and pure-base/pure-extension operands as well as
			// dense values,checking shortcuts against independent Go arithmetic.
			switch j % 8 {
			case 0:
				left[j] = 0
			case 1:
				left[j] = 1
			case 2:
				right[j] = 0
			case 3:
				right[j] = 1
			case 4:
				left[j] &= (uint64(1) << uint(s)) - 1
			case 5:
				left[j] = uint64(1) << uint(s)
			}
			want[j] = wideTestMul(f, left[j], right[j])
		}
		saved := append([]uint64(nil), right...)
		if s <= 16 {
			a, b := make([]uint32, len(left)), make([]uint32, len(right))
			for j := range a {
				a[j], b[j] = uint32(left[j]), uint32(right[j])
			}
			if _, err = m.Pointwise32(a, b, 4); err != nil {
				t.Fatal(err)
			}
			for j, v := range a {
				if uint64(v) != want[j] || uint64(b[j]) != saved[j] {
					t.Fatal("narrow scalar mismatch")
				}
			}
		}
		if _, err = m.Pointwise64(left, right, 4); err != nil || !reflect.DeepEqual(left, want) || !reflect.DeepEqual(right, saved) {
			t.Fatal("wide scalar mismatch", err)
		}
		before := append([]uint64(nil), left...)
		for _, call := range []func() error{
			func() error { _, e := m.Pointwise64(left, left, 4); return e },
			func() error { _, e := m.Pointwise64(left, right[:172], 4); return e },
			func() error { _, e := m.Pointwise64(left, right, 0); return e },
			func() error { _, e := m.Pointwise64(nil, nil, 4); return e },
		} {
			if err = call(); err == nil || !reflect.DeepEqual(left, before) {
				t.Fatal("pointwise admission/mutation", err)
			}
		}
		right[len(right)-1] = uint64(1) << uint(2*s)
		if _, err = m.Pointwise64(left, right, 4); err == nil || !reflect.DeepEqual(left, before) {
			t.Fatal("field validation before mutation")
		}
		m.Close()
		if _, err = m.Pointwise64(left, right, 4); err == nil {
			t.Fatal("closed owner")
		}
	}
}
