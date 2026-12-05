//go:build js && wasm

package main

import (
	"runtime/debug"
	"syscall/js"
)

func main() {
	debug.SetGCPercent(35)
	debug.SetMemoryLimit(512 << 20)

	arena := NewBufferArena()
	registerBridge(arena)

	js.Global().Get("console").Call("log", "pdfcpu-wasm v2 (BufferArena) carregado com sucesso!")

	select {}
}
