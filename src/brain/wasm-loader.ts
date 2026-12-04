// src/wasm-loader.ts
import { BASE_PATH } from "@app/constants/app";

interface GoRuntimeInstance {
  importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

type GoRuntimeConstructor = new () => GoRuntimeInstance;

function getGoConstructor(): GoRuntimeConstructor | undefined {
  return (globalThis as unknown as { Go?: GoRuntimeConstructor }).Go;
}

function loadScript(url: string): Promise<void> {
  return new Promise((resolve, reject) => {
    if (getGoConstructor()) {
      resolve();
      return;
    }
    const script = document.createElement("script");
    if (new URL(url, window.location.href).origin !== window.location.origin) {
      script.crossOrigin = "anonymous";
    }
    script.src = url;
    script.onload = () => resolve();
    script.onerror = (err) => reject(err);
    document.body.appendChild(script);
  });
}

async function instantiateWasm(
  url: string,
  importObject: WebAssembly.Imports
): Promise<WebAssembly.WebAssemblyInstantiatedSource> {
  if (typeof WebAssembly.instantiateStreaming === "function") {
    try {
      const response = await fetch(url);
      return await WebAssembly.instantiateStreaming(response, importObject);
    } catch (e) {
      console.warn("WebAssembly.instantiateStreaming failed, falling back to arrayBuffer:", e);
    }
  }
  const response = await fetch(url);
  const buffer = await response.arrayBuffer();
  return await WebAssembly.instantiate(buffer, importObject);
}

/**
 * Inicializa e retorna a instância bruta do Go Wasm.
 */
export async function initWasmModule(wasmFileName: string): Promise<void> {
  if (typeof window === "undefined") {
    throw new Error("Wasm is only supported in browser environments");
  }

  const origin = window.location.origin;
  const cdnBase = import.meta.env.VITE_WASM_BASE_URL?.trim().replace(/\/+$/, "");
  const wasmBaseUrl = cdnBase || `${origin}${BASE_PATH}/wasm`;
  const wasmExecUrl = `${wasmBaseUrl}/wasm_exec.js`;
  const wasmUrl = `${wasmBaseUrl}/${wasmFileName}`;

  if (!getGoConstructor()) {
    await loadScript(wasmExecUrl);
  }

  const GoCtor = getGoConstructor();
  if (!GoCtor) {
    throw new Error("Failed to load Go WASM execution environment from wasm_exec.js");
  }

  const go = new GoCtor();
  const { instance } = await instantiateWasm(wasmUrl, go.importObject);

  // Executa o Go em background (não bloqueia)
  go.run(instance);
}

/**
 * Auxiliar para aguardar uma função global injetada pelo Go ficar pronta.
 */
export async function waitForGlobalFunction(fnName: string, retries = 50, delay = 10): Promise<void> {
  const globals = globalThis as unknown as Record<string, unknown>;
  for (let i = 0; i < retries; i++) {
    if (typeof globals[fnName] === "function") {
      return;
    }
    await new Promise((resolve) => setTimeout(resolve, delay));
  }
  throw new Error(`Function ${fnName} was not registered by Go WebAssembly module`);
}