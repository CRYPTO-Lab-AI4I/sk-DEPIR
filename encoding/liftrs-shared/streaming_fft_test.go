package liftrs

import "testing"

func TestStreamingFileFFTPlan(t *testing.T) {
	o := fileFFTOptions{Elements: 1 << 36, Width: 8, TileBytes: 64 << 20, TransposeEdge: 2048, HostLimit: 4 << 30, FuseLevels: 4}
	p, err := newFileFFTPlan(o)
	if err != nil || p.Rows != 1<<18 || p.Columns != 1<<18 || p.HostPayloadBytes != 256<<20 {
		t.Fatal("s18 file storage plan", p, err)
	}
	if p.Forward.Bytes != 512<<30 || p.Forward.ReadCalls != 1<<25 || p.Forward.WriteCalls != 1<<25 {
		t.Fatal("full-size transpose accounting", p.Forward)
	}
	for _, change := range []func(*fileFFTOptions){func(o *fileFFTOptions) { o.Width = 3 }, func(o *fileFFTOptions) { o.Elements++ }, func(o *fileFFTOptions) { o.Elements = 1 << 41 }, func(o *fileFFTOptions) { o.TileBytes = 1 }, func(o *fileFFTOptions) { o.HostLimit = 1 }, func(o *fileFFTOptions) { o.FuseLevels = 20 }, func(o *fileFFTOptions) { o.TransposeEdge = 1 << 18 }} {
		bad := o
		change(&bad)
		if _, err := newFileFFTPlan(bad); err == nil {
			t.Fatal("invalid file FFT plan", bad)
		}
	}
}
