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
// Optional byte-field views keep these API offsets logical/native and the base
// offset physical; storedBytes translates extents for admission and alias checks.
// This lets two prefix operands share a file without an additional work file.
type fileRegion struct {
	file          *os.File
	offset, bytes uint64
	fieldBits     int
	resident      *residentExtent
	native        *nativeWorkspace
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
	return fileRegion{file: file, offset: offset, bytes: bytes}, nil
}
func (r fileRegion) ReadAt(p []byte, offset int64) (int, error) {
	if offset < 0 || uint64(offset) > r.bytes || uint64(len(p)) > r.bytes-uint64(offset) {
		return 0, io.ErrUnexpectedEOF
	}
	if r.native != nil {
		return r.native.readBytes(r, p, uint64(offset))
	}
	if r.fieldBits != 0 {
		return r.readFields(p, offset)
	}
	return r.readPhysical(p, int64(r.offset)+offset)
}
func (r fileRegion) WriteAt(p []byte, offset int64) (int, error) {
	if offset < 0 || uint64(offset) > r.bytes || uint64(len(p)) > r.bytes-uint64(offset) {
		return 0, io.ErrShortWrite
	}
	if r.native != nil {
		return r.native.writeBytes(r, p, uint64(offset))
	}
	if r.fieldBits != 0 {
		return r.writeFields(p, offset)
	}
	return r.writePhysical(p, int64(r.offset)+offset)
}
func checkFileRegions(a, b fileRegion) error {
	for _, r := range []fileRegion{a, b} {
		if e := validateFileRegion(r); e != nil {
			return e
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
	if os.SameFile(x, y) && a.offset < b.offset+b.storedBytes(b.bytes) && b.offset < a.offset+a.storedBytes(a.bytes) {
		return fmt.Errorf("overlapping file regions")
	}
	return nil
}
