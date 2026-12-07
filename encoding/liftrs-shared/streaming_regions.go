package liftrs

import (
	"fmt"
	"io"
	"math"
	"os"
)

// fileRegion borrows an already sized private file extent. Offsets passed through
// ReaderAt/WriterAt are region-relative; metadata/affine coordinates remain local
// to the transform domain. The owning file is neither truncated nor closed.
// This lets two prefix operands share a file without an additional work file.
type fileRegion struct {
	file          *os.File
	offset, bytes uint64
}

func newFileRegion(file *os.File, offset, bytes uint64) (fileRegion, error) {
	var r fileRegion
	if file == nil || bytes == 0 || offset > math.MaxInt64 || bytes > math.MaxInt64-offset {
		return r, fmt.Errorf("file region extent/offset")
	}
	info, err := file.Stat()
	if err != nil {
		return r, err
	}
	if !info.Mode().IsRegular() || info.Size() < int64(offset+bytes) {
		return r, fmt.Errorf("file region truncated/not regular")
	}
	return fileRegion{file, offset, bytes}, nil
}
func (r fileRegion) ReadAt(p []byte, offset int64) (int, error) {
	if offset < 0 || uint64(offset) > r.bytes || uint64(len(p)) > r.bytes-uint64(offset) {
		return 0, io.ErrUnexpectedEOF
	}
	return r.file.ReadAt(p, int64(r.offset)+offset)
}
func (r fileRegion) WriteAt(p []byte, offset int64) (int, error) {
	if offset < 0 || uint64(offset) > r.bytes || uint64(len(p)) > r.bytes-uint64(offset) {
		return 0, io.ErrShortWrite
	}
	return r.file.WriteAt(p, int64(r.offset)+offset)
}
func checkFileRegions(a, b fileRegion) error {
	for _, r := range []fileRegion{a, b} {
		checked, err := newFileRegion(r.file, r.offset, r.bytes)
		if err != nil || checked != r {
			return fmt.Errorf("invalid file region")
		}
	}
	x, err := a.file.Stat()
	if err != nil {
		return err
	}
	y, err := b.file.Stat()
	if err != nil {
		return err
	}
	if os.SameFile(x, y) && a.offset < b.offset+b.bytes && b.offset < a.offset+a.bytes {
		return fmt.Errorf("overlapping file regions")
	}
	return nil
}
