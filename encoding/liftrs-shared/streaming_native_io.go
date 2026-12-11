package liftrs

import (
	"encoding/binary"
	"unsafe"
)

var streamingLittleEndian = func() bool {
	var marker [2]byte
	binary.NativeEndian.PutUint16(marker[:], 1)
	return marker[0] == 1
}()

// nativeWordBytes borrows pointer-free words for synchronous I/O or copy only.
// The caller keeps the words alive, checks extents and never retains the view.
// The view represents file bytes only on a little-endian host.
func nativeWordBytes[Word transposeWord](words []Word) []byte {
	if len(words) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&words[0])), len(words)*int(unsafe.Sizeof(words[0])))
}

// decodeFileWords runs only after a complete successful read into staging. Keep
// that staging so a truncated/error read cannot partially change the destination.
// The explicit endian flag lets tests exercise the portable scalar fallback.
func decodeFileWords[Word transposeWord](words []Word, raw []byte, littleEndian bool) {
	if littleEndian {
		copy(nativeWordBytes(words), raw)
		return
	}
	var zero Word
	if _, narrow := any(zero).(uint32); narrow {
		for j := range words {
			words[j] = Word(binary.LittleEndian.Uint32(raw[4*j:]))
		}
	} else {
		for j := range words {
			words[j] = Word(binary.LittleEndian.Uint64(raw[8*j:]))
		}
	}
}

// encodeFileWords borrows source bytes on little-endian hosts; WriterAt must
// consume them synchronously without modifying/retaining them (its I/O contract).
// Big-endian hosts retain explicit little-endian serialization into staging.
func encodeFileWords[Word transposeWord](words []Word, staging []byte, littleEndian bool) []byte {
	if littleEndian {
		return nativeWordBytes(words)
	}
	var zero Word
	if _, narrow := any(zero).(uint32); narrow {
		for j, value := range words {
			binary.LittleEndian.PutUint32(staging[4*j:], uint32(value))
		}
	} else {
		for j, value := range words {
			binary.LittleEndian.PutUint64(staging[8*j:], uint64(value))
		}
	}
	return staging
}
