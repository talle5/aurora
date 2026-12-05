package main

import (
	"bytes"
	"runtime"
	"sync"
	"unsafe"
)

const (
	initialSlabCap = 4 << 20  // 4 MiB pre-allocated slab covers common PDFs without growth
	maxRetainedCap = 32 << 20 // 32 MiB high-water mark: reclaim oversized buffers after use
)

// BufferArena manages reusable contiguous buffers in WASM linear memory
// so JS can stream inputs directly and read outputs zero-copy via mem.buffer.
type BufferArena struct {
	mu         sync.Mutex
	inBuf      []byte
	outBuf     bytes.Buffer
	scratchBuf bytes.Buffer
	activeOut  []byte
}

func NewBufferArena() *BufferArena {
	a := &BufferArena{
		inBuf: make([]byte, 0, initialSlabCap),
	}
	a.outBuf.Grow(initialSlabCap)
	return a
}

func (a *BufferArena) AcquireInput(n int) []byte {
	a.mu.Lock()
	defer a.mu.Unlock()

	if n <= 0 {
		a.inBuf = a.inBuf[:0]
		return nil
	}
	if cap(a.inBuf) < n {
		a.inBuf = make([]byte, n)
	} else {
		a.inBuf = a.inBuf[:n]
	}
	return a.inBuf
}

func (a *BufferArena) InputBytes() []byte {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.inBuf
}

func (a *BufferArena) PrepareOut(estimated int) *bytes.Buffer {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.outBuf.Reset()
	if estimated > 0 {
		a.outBuf.Grow(estimated)
	}
	return &a.outBuf
}

func (a *BufferArena) PrepareScratch(estimated int) *bytes.Buffer {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.scratchBuf.Reset()
	if estimated > 0 {
		a.scratchBuf.Grow(estimated)
	}
	return &a.scratchBuf
}

func (a *BufferArena) PinOutput(b []byte) uintptr {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.activeOut = b
	if len(b) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&b[0]))
}

func (a *BufferArena) Release() {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.activeOut = nil
	shouldGC := false

	if cap(a.inBuf) > maxRetainedCap {
		a.inBuf = make([]byte, 0, initialSlabCap)
		shouldGC = true
	} else {
		a.inBuf = a.inBuf[:0]
	}

	if a.outBuf.Cap() > maxRetainedCap {
		a.outBuf = bytes.Buffer{}
		a.outBuf.Grow(initialSlabCap)
		shouldGC = true
	} else {
		a.outBuf.Reset()
	}

	if a.scratchBuf.Cap() > maxRetainedCap {
		a.scratchBuf = bytes.Buffer{}
		shouldGC = true
	} else {
		a.scratchBuf.Reset()
	}

	if shouldGC {
		runtime.GC()
	}
}
