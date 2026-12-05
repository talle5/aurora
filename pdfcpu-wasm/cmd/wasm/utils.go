//go:build js && wasm

package main

import (
	"encoding/json"
	"fmt"
	"runtime/debug"
	"syscall/js"
	"unsafe"
)

func jsPromise(fn func(resolve, reject js.Value)) js.Value {
	var handler js.Func
	handler = js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		defer handler.Release()

		resolve := args[0]
		reject := args[1]
		go fn(resolve, reject)
		return nil
	})
	return js.Global().Get("Promise").New(handler)
}

func registerBridge(arena *BufferArena) {
	manifestJSON, err := json.Marshal(buildManifest(operationRegistry))
	if err != nil {
		panic(fmt.Sprintf("falha ao serializar manifesto WASM: %v", err))
	}
	manifestStr := string(manifestJSON)

	js.Global().Set("pdfcpuGetManifest", js.FuncOf(func(this js.Value, args []js.Value) any {
		return manifestStr
	}))

	js.Global().Set("pdfcpuAllocInput", js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) < 1 {
			return uint32(0)
		}
		n := args[0].Int()
		slice := arena.AcquireInput(n)
		if len(slice) == 0 {
			return uint32(0)
		}
		return uint32(uintptr(unsafe.Pointer(&slice[0])))
	}))

	runAsync := func(fn func(rawReq string) (ExecResponse, error)) js.Func {
		return js.FuncOf(func(this js.Value, args []js.Value) any {
			return jsPromise(func(resolve, reject js.Value) {
				defer func() {
					if r := recover(); r != nil {
						debug.PrintStack()
						arena.Release()
						reject.Invoke(fmt.Sprintf("pdfcpu-wasm panic: %v", r))
					}
				}()

				if len(args) < 1 {
					arena.Release()
					reject.Invoke("esperado 1 argumento JSON")
					return
				}

				res, err := fn(args[0].String())
				if err != nil {
					arena.Release()
					reject.Invoke(err.Error())
					return
				}

				resJSON, err := json.Marshal(res)
				if err != nil {
					arena.Release()
					reject.Invoke(fmt.Sprintf("falha ao serializar resposta JSON: %v", err))
					return
				}

				resolve.Invoke(string(resJSON))
			})
		})
	}

	js.Global().Set("pdfcpuExec", runAsync(func(rawReq string) (ExecResponse, error) {
		return executeRequest(arena, rawReq)
	}))

	js.Global().Set("pdfcpuPipeline", runAsync(func(rawReq string) (ExecResponse, error) {
		return executePipeline(arena, rawReq)
	}))

	js.Global().Set("pdfcpuRelease", js.FuncOf(func(this js.Value, args []js.Value) any {
		arena.Release()
		return nil
	}))
}
