/// <reference lib="webworker" />

import {
  PROTOCOL_VERSION,
  type ExecRequest,
  type ExecResponse,
  type InputFileDesc,
  type InputFileEntry,
  type PdfcpuWorkerRequest,
  type PdfcpuWorkerResponse,
  type PipelineRequest,
  type WasmManifest,
} from "@app/brain/protocol";

declare const self: DedicatedWorkerGlobalScope;

interface GoRuntimeInstance {
  importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

type GoRuntimeConstructor = new () => GoRuntimeInstance;

interface WasmBridgeGlobals {
  Go?: GoRuntimeConstructor;
  pdfcpuGetManifest?: () => string;
  pdfcpuAllocInput?: (totalBytes: number) => number;
  pdfcpuExec?: (requestJson: string) => Promise<string>;
  pdfcpuPipeline?: (requestJson: string) => Promise<string>;
  pdfcpuRelease?: () => void;
}

let wasmMemory: WebAssembly.Memory | null = null;
let initialized = false;

function getGlobals(): WasmBridgeGlobals {
  return globalThis as unknown as WasmBridgeGlobals;
}

async function loadWasmExec(url: string): Promise<void> {
  if (getGlobals().Go) {
    return;
  }

  try {
    await import(/* @vite-ignore */ url);
    if (getGlobals().Go) {
      return;
    }
  } catch {
    // Classic workers fall back to importScripts when dynamic import is disallowed.
  }

  if (typeof self.importScripts === "function") {
    self.importScripts(url);
  }
}

async function waitForGlobals(retries = 100, delayMs = 10): Promise<void> {
  for (let i = 0; i < retries; i++) {
    const g = getGlobals();
    if (
      typeof g.pdfcpuGetManifest === "function" &&
      typeof g.pdfcpuAllocInput === "function" &&
      typeof g.pdfcpuExec === "function" &&
      typeof g.pdfcpuPipeline === "function" &&
      typeof g.pdfcpuRelease === "function"
    ) {
      return;
    }
    await new Promise((resolve) => setTimeout(resolve, delayMs));
  }
  throw new Error("Go WebAssembly bridge functions were not registered in time");
}

function postMessageTyped(msg: PdfcpuWorkerResponse): void {
  self.postMessage(msg);
}

async function handleInit(
  wasmExecUrl: string,
  wasmModule: WebAssembly.Module,
): Promise<void> {
  await loadWasmExec(wasmExecUrl);

  const GoCtor = getGlobals().Go;
  if (!GoCtor) {
    throw new Error(`Failed to load Go runtime from ${wasmExecUrl}`);
  }

  const go = new GoCtor();
  const instance = await WebAssembly.instantiate(wasmModule, go.importObject);

  const exportedMem = instance.exports.mem;
  if (!(exportedMem instanceof WebAssembly.Memory)) {
    throw new Error("WASM module did not export WebAssembly.Memory as 'mem'");
  }
  wasmMemory = exportedMem;

  void go.run(instance);
  await waitForGlobals();

  const rawManifest = getGlobals().pdfcpuGetManifest?.();
  if (typeof rawManifest !== "string") {
    throw new Error(
      "Incompatible pdfcpu.wasm: pdfcpuGetManifest() did not return a JSON string. Run `npm run wasm:build` or update WASM.",
    );
  }

  const manifest = JSON.parse(rawManifest) as WasmManifest;
  if (manifest.protocolVersion !== PROTOCOL_VERSION) {
    throw new Error(
      `pdfcpu.wasm protocol version mismatch: expected v${PROTOCOL_VERSION}, got v${String(manifest.protocolVersion)}`,
    );
  }

  initialized = true;
  postMessageTyped({ type: "ready", manifest });
}

async function streamFilesIntoWasm(
  entries: InputFileEntry[],
): Promise<InputFileDesc[]> {
  const g = getGlobals();
  if (!wasmMemory || !g.pdfcpuAllocInput) {
    throw new Error("WASM bridge not initialized");
  }

  const totalBytes = entries.reduce((sum, entry) => sum + entry.file.size, 0);
  const inPtr = g.pdfcpuAllocInput(totalBytes);
  const descs: InputFileDesc[] = [];

  if (totalBytes === 0) {
    for (const entry of entries) {
      descs.push({
        role: entry.role ?? "input",
        name: entry.file.name,
        mime: entry.file.type || "application/octet-stream",
        offset: 0,
        length: 0,
      });
    }
    return descs;
  }

  let offset = 0;
  for (const entry of entries) {
    const startOffset = offset;
    const reader = entry.file.stream().getReader();

    try {
      while (true) {
        const { done, value } = await reader.read();
        if (done) {
          break;
        }
        if (value.byteLength === 0) {
          continue;
        }
        if (offset + value.byteLength > totalBytes) {
          throw new Error(
            `File ${entry.file.name} exceeded declared byte size (${totalBytes})`,
          );
        }
        // Re-create the view from wasmMemory.buffer in case memory.grow() happened before streaming.
        const heap = new Uint8Array(wasmMemory.buffer);
        heap.set(value, inPtr + offset);
        offset += value.byteLength;
      }
    } finally {
      reader.releaseLock();
    }

    descs.push({
      role: entry.role ?? "input",
      name: entry.file.name,
      mime: entry.file.type || "application/octet-stream",
      offset: startOffset,
      length: offset - startOffset,
    });
  }

  return descs;
}

function materializeOutputFiles(res: ExecResponse): File[] {
  if (!wasmMemory) {
    throw new Error("WASM memory unavailable");
  }
  // Always acquire a fresh view AFTER pdfcpuExec/pdfcpuPipeline resolves,
  // because Go heap growth (memory.grow) detaches previous ArrayBuffers.
  const mem = new Uint8Array(wasmMemory.buffer);
  return res.files.map((desc) => {
    if (desc.length === 0) {
      return new File([], desc.name, { type: desc.mime });
    }
    const start = res.ptr + desc.offset;
    const end = start + desc.length;
    if (start < 0 || end > mem.byteLength) {
      throw new Error(
        `WASM output slice out of bounds: [${start}, ${end}) > ${mem.byteLength}`,
      );
    }
    const view = mem.subarray(start, end);
    return new File([view], desc.name, { type: desc.mime });
  });
}

async function handleWork(
  msg: Extract<PdfcpuWorkerRequest, { type: "exec" | "pipeline" }>,
): Promise<void> {
  const g = getGlobals();
  const currentMemBytes = () => wasmMemory?.buffer.byteLength ?? 0;

  try {
    if (!initialized || !wasmMemory || !g.pdfcpuExec || !g.pdfcpuPipeline) {
      throw new Error("WASM worker is not initialized");
    }

    const fileDescs = await streamFilesIntoWasm(msg.files);

    let rawResponse: string;
    if (msg.type === "exec") {
      const req: ExecRequest = {
        op: msg.op,
        files: fileDescs,
        params: msg.params,
      };
      rawResponse = await g.pdfcpuExec(JSON.stringify(req));
    } else {
      const req: PipelineRequest = {
        files: fileDescs,
        steps: msg.steps,
      };
      rawResponse = await g.pdfcpuPipeline(JSON.stringify(req));
    }

    let outFiles: File[];
    let meta: Record<string, unknown> | undefined;
    try {
      const parsed = JSON.parse(rawResponse) as ExecResponse;
      outFiles = materializeOutputFiles(parsed);
      meta = parsed.meta;
    } finally {
      g.pdfcpuRelease?.();
    }

    postMessageTyped({
      type: "result",
      id: msg.id,
      files: outFiles,
      meta,
      memBytes: currentMemBytes(),
    });
  } catch (err) {
    try {
      g.pdfcpuRelease?.();
    } catch {
      // Ignore cleanup failures during error unwinding.
    }
    const message = err instanceof Error ? err.message : String(err);
    postMessageTyped({
      type: "error",
      id: msg.id,
      message,
      memBytes: currentMemBytes(),
    });
  }
}

self.addEventListener("message", (event: MessageEvent<PdfcpuWorkerRequest>) => {
  const msg = event.data;
  if (msg.type === "init") {
    void handleInit(msg.wasmExecUrl, msg.wasmModule).catch((err) => {
      const message = err instanceof Error ? err.message : String(err);
      postMessageTyped({ type: "initError", message });
    });
    return;
  }

  void handleWork(msg);
});
