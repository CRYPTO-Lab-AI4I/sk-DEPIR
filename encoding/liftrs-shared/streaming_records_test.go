package liftrs

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"testing"
)

func TestStreamingByteRecordsCodec(t *testing.T) {
	for _, s := range []int{4, 16, 17, 18, 20} {
		b := min(12, 2*s)
		layout, e := newOutputRecordLayout(s, b, "byte")
		if e != nil {
			t.Fatal(e)
		}
		bucket := (uint64(1) << uint(b)) - 1
		keys := []uint64{bucket << layout.low, (bucket << layout.low) | ((uint64(1) << layout.low) - 1)}
		full := make([]byte, 16)
		for j, key := range keys {
			binary.LittleEndian.PutUint64(full[j*8:], key<<uint(s)|((uint64(1)<<uint(s))-1))
		}
		encoded, decoded := make([]byte, 2*layout.width), make([]byte, 16)
		digest := sha256.Sum256(full)
		if e = layout.encode(full, encoded, bucket); e != nil {
			t.Fatal(e)
		}
		if e = layout.decode(encoded, decoded, bucket); e != nil || !bytes.Equal(full, decoded) {
			t.Fatal("record roundtrip", s, e)
		}
		if e = layout.decode(encoded, decoded, bucket-1); e != nil {
			t.Fatal(e)
		}
		if sha256.Sum256(decoded) == digest {
			t.Fatal("omitted prefix not bound by full-tag hash")
		}
		if e = layout.encode(full, encoded, bucket-1); e == nil {
			t.Fatal("wrong source bucket accepted")
		}
		if layout.bits%8 != 0 {
			encoded[layout.width-1] |= 128
			if e = layout.decode(encoded, decoded, bucket); e == nil {
				t.Fatal("padding silently dropped")
			}
		}
	}
}

func TestStreamingByteRecordsCapacity(t *testing.T) {
	for _, s := range []int{16, 17, 18} {
		h := streamingFixture(s)
		h.Version = 2
		if s > 16 {
			h.Version = 3
		}
		scalingCodeLayout(&h)
		o := clientFixtureOptions(h, "cpu")
		o.DiskMode = "reuse"
		o.Prefix.InPlace = true
		o.Full.InPlace = true
		o.Output.Consume = true
		o.Output.RecordPacking = "byte"
		p, e := newFileClientPlan(h, o)
		want := uint64(8)
		if s == 16 {
			want = 5
		}
		if e != nil || p.WorkspaceBytes != want*h.N {
			t.Fatal("field-slot peak omitted", s, p, e)
		}
		o.Output.RecordPacking = "auto"
		if _, e = newFileClientPlan(h, o); e == nil {
			t.Fatal("implicit record format")
		}
	}
	o := outputTestPlan(t, "bucket").Options
	o.RecordPacking = "byte"
	if _, e := newFileOutputPlan(outputTestPlan(t, "bucket").Header, o); e == nil {
		t.Fatal("packing outside consuming path")
	}
}
