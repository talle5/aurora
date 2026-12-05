import { BASE_PATH } from "@app/constants/app";
import type {
  InputFileEntry,
  PdfMethodName,
  PdfcpuWorkerRequest,
  PdfcpuWorkerResponse,
  PipelineStep,
  WasmManifest,
} from "@app/brain/protocol";
import PdfcpuWorkerCtor from "@app/workers/pdfcpuWorker?worker";

const MEMORY_RECYCLE_THRESHOLD_BYTES = 128 * 1024 * 1024;
const IDLE_TIMEOUT_MS = 2 * 60 * 1000;

export interface BridgeResult {
  files: File[];
  meta?: Record<string, unknown>;
}

interface QueuedTask {
  id: number;
  buildMessage: () => Extract<PdfcpuWorkerRequest, { type: "exec" | "pipeline" }>;
  resolve: (result: BridgeResult) => void;
  reject: (reason: unknown) => void;
  signal?: AbortSignal;
  abortCleanup?: () => void;
}

interface ActiveWorkerHandle {
  worker: Worker;
  ready: Promise<WasmManifest>;
}

let compiledModulePromise: Promise<WebAssembly.Module> | null = null;
let workerHandle: ActiveWorkerHandle | null = null;
let activeTask: QueuedTask | null = null;
let idleTimer: ReturnType<typeof setTimeout> | null = null;
let nextRequestId = 1;
let lastMemBytes = 0;

const taskQueue: QueuedTask[] = [];

function resolveWasmUrls(): { wasmExecUrl: string; wasmUrl: string } {
  if (typeof window === "undefined") {
    throw new Error("WASM bridge is only supported in browser environments");
  }
  const origin = window.location.origin;
  const cdnBase = import.meta.env.VITE_WASM_BASE_URL?.trim().replace(
    /\/+$/,
    "",
  );
  const base = cdnBase || `${origin}${BASE_PATH}/wasm`;
  return {
    wasmExecUrl: `${base}/wasm_exec.js`,
    wasmUrl: `${base}/pdfcpu.wasm`,
  };
}

function getCompiledWasmModule(wasmUrl: string): Promise<WebAssembly.Module> {
  if (compiledModulePromise) {
    return compiledModulePromise;
  }

  compiledModulePromise = (async () => {
    if (typeof WebAssembly.compileStreaming === "function") {
      try {
        const res = await fetch(wasmUrl);
        if (!res.ok) {
          throw new Error(`HTTP ${res.status} fetching ${wasmUrl}`);
        }
        return await WebAssembly.compileStreaming(res);
      } catch (err) {
        console.warn(
          "WebAssembly.compileStreaming failed, falling back to arrayBuffer:",
          err,
        );
      }
    }

    const res = await fetch(wasmUrl);
    if (!res.ok) {
      throw new Error(`HTTP ${res.status} fetching ${wasmUrl}`);
    }
    const bytes = await res.arrayBuffer();
    return await WebAssembly.compile(bytes);
  })().catch((err) => {
    compiledModulePromise = null;
    throw err;
  });

  return compiledModulePromise;
}

function clearIdleTimer(): void {
  if (idleTimer !== null) {
    clearTimeout(idleTimer);
    idleTimer = null;
  }
}

function scheduleIdleRecycle(): void {
  clearIdleTimer();
  if (!workerHandle || activeTask || taskQueue.length > 0) {
    return;
  }
  idleTimer = setTimeout(() => {
    idleTimer = null;
    if (!activeTask && taskQueue.length === 0) {
      terminateWorker();
    }
  }, IDLE_TIMEOUT_MS);
}

function terminateWorker(): void {
  clearIdleTimer();
  if (workerHandle) {
    workerHandle.worker.terminate();
    workerHandle = null;
  }
  lastMemBytes = 0;
}

function finishActiveTask(): QueuedTask | null {
  const finished = activeTask;
  activeTask = null;
  finished?.abortCleanup?.();
  return finished;
}

function ensureWorker(): ActiveWorkerHandle {
  clearIdleTimer();
  if (workerHandle) {
    return workerHandle;
  }

  const { wasmExecUrl, wasmUrl } = resolveWasmUrls();
  const worker = new PdfcpuWorkerCtor();

  let resolveReady!: (manifest: WasmManifest) => void;
  let rejectReady!: (err: unknown) => void;
  const ready = new Promise<WasmManifest>((resolve, reject) => {
    resolveReady = resolve;
    rejectReady = reject;
  });

  const handle: ActiveWorkerHandle = { worker, ready };
  workerHandle = handle;

  worker.addEventListener(
    "message",
    (event: MessageEvent<PdfcpuWorkerResponse>) => {
      if (workerHandle !== handle) {
        return;
      }
      const msg = event.data;

      if (msg.type === "ready") {
        resolveReady(msg.manifest);
        return;
      }

      if (msg.type === "initError") {
        const err = new Error(msg.message);
        rejectReady(err);
        terminateWorker();
        const running = finishActiveTask();
        running?.reject(err);
        void pumpQueue();
        return;
      }

      lastMemBytes = msg.memBytes;

      if (!activeTask || activeTask.id !== msg.id) {
        return;
      }

      const task = finishActiveTask();
      if (!task) {
        return;
      }

      if (msg.type === "result") {
        task.resolve({ files: msg.files, meta: msg.meta });
      } else {
        task.reject(new Error(msg.message));
      }

      if (
        taskQueue.length === 0 &&
        lastMemBytes > MEMORY_RECYCLE_THRESHOLD_BYTES
      ) {
        terminateWorker();
      } else {
        scheduleIdleRecycle();
      }

      void pumpQueue();
    },
  );

  worker.addEventListener("error", (event: ErrorEvent) => {
    if (workerHandle !== handle) {
      return;
    }
    const err = new Error(
      event.message || "Unexpected error in pdfcpu WASM worker",
    );
    rejectReady(err);
    terminateWorker();
    const running = finishActiveTask();
    running?.reject(err);
    void pumpQueue();
  });

  void getCompiledWasmModule(wasmUrl)
    .then((wasmModule) => {
      if (workerHandle !== handle) {
        return;
      }
      const initReq: PdfcpuWorkerRequest = {
        type: "init",
        wasmExecUrl,
        wasmModule,
      };
      worker.postMessage(initReq);
    })
    .catch((err) => {
      if (workerHandle !== handle) {
        return;
      }
      rejectReady(err);
      terminateWorker();
      const running = finishActiveTask();
      running?.reject(err);
      void pumpQueue();
    });

  return handle;
}

async function pumpQueue(): Promise<void> {
  if (activeTask || taskQueue.length === 0) {
    scheduleIdleRecycle();
    return;
  }

  const next = taskQueue.shift();
  if (!next) {
    return;
  }

  if (next.signal?.aborted) {
    next.reject(next.signal.reason ?? new DOMException("Aborted", "AbortError"));
    void pumpQueue();
    return;
  }

  activeTask = next;
  if (next.signal) {
    const onAbort = () => {
      if (activeTask !== next) {
        return;
      }
      const reason =
        next.signal?.reason ?? new DOMException("Aborted", "AbortError");
      finishActiveTask();
      terminateWorker();
      next.reject(reason);
      void pumpQueue();
    };
    next.signal.addEventListener("abort", onAbort, { once: true });
    next.abortCleanup = () => next.signal?.removeEventListener("abort", onAbort);
  }

  try {
    const handle = ensureWorker();
    await handle.ready;
    if (activeTask !== next || workerHandle !== handle) {
      return;
    }
    handle.worker.postMessage(next.buildMessage());
  } catch (err) {
    if (activeTask === next) {
      finishActiveTask();
      next.reject(err);
      void pumpQueue();
    }
  }
}

function enqueueTask(
  buildMessage: QueuedTask["buildMessage"],
  signal?: AbortSignal,
): Promise<BridgeResult> {
  if (signal?.aborted) {
    return Promise.reject(
      signal.reason ?? new DOMException("Aborted", "AbortError"),
    );
  }

  const id = nextRequestId++;
  return new Promise<BridgeResult>((resolve, reject) => {
    const task: QueuedTask = {
      id,
      buildMessage: () => ({ ...buildMessage(), id }),
      resolve,
      reject,
      signal,
    };

    if (signal) {
      const onQueuedAbort = () => {
        const idx = taskQueue.indexOf(task);
        if (idx !== -1) {
          taskQueue.splice(idx, 1);
          reject(signal.reason ?? new DOMException("Aborted", "AbortError"));
        }
      };
      signal.addEventListener("abort", onQueuedAbort, { once: true });
      task.abortCleanup = () =>
        signal.removeEventListener("abort", onQueuedAbort);
    }

    taskQueue.push(task);
    void pumpQueue();
  });
}

export function execOperation(
  op: PdfMethodName,
  files: InputFileEntry[],
  params: Record<string, unknown> = {},
  signal?: AbortSignal,
): Promise<BridgeResult> {
  return enqueueTask(
    () => ({
      type: "exec",
      id: 0,
      op,
      files,
      params,
    }),
    signal,
  );
}

export function execPipeline(
  files: InputFileEntry[],
  steps: PipelineStep[],
  signal?: AbortSignal,
): Promise<BridgeResult> {
  return enqueueTask(
    () => ({
      type: "pipeline",
      id: 0,
      files,
      steps,
    }),
    signal,
  );
}

export function recycleWorker(): void {
  if (activeTask) {
    const task = finishActiveTask();
    terminateWorker();
    task?.reject(new Error("pdfcpu WASM worker recycled"));
    void pumpQueue();
    return;
  }
  terminateWorker();
}
