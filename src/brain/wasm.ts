import { initWasmModule, waitForGlobalFunction } from "@app/brain/wasm-loader";
import { encodeEnvelope, decodeEnvelope } from "@app/brain/utils";

export type PdfData = Uint8Array[];
export type PdfWasmFunction = (files: PdfData, params?: Record<string, unknown>) => Promise<Uint8Array[]>;
export type PdfMethodName =
  | "merge"
  | "rotate"
  | "optimize"
  | "crop"
  | "zoom"
  | "validateSignatures"
  | "encrypt"
  | "unlockForm"
  | "removeSignatures"
  | "removePages"
  | "extractImages"
  | "addWaterMark"
  | "removePassword"
  | "getInfo"
  | "booklet"
  | "singlePage";

// Cria as 11 funções tipadas numa tacada só
export type PdfEngine = Record<PdfMethodName, PdfWasmFunction>;

let engineInstance: PdfEngine | null = null;

export async function loadPdfCpu(): Promise<PdfEngine> {
  if (engineInstance) {
    return engineInstance;
  }

  await initWasmModule("pdfcpu.wasm");
  await waitForGlobalFunction("pdfcpuGetManifest");

  const wasmGlobals = globalThis as unknown as Record<string, unknown>;
  const getManifest = wasmGlobals.pdfcpuGetManifest as () => Record<string, number>;
  const manifest = getManifest();

  const call = async (func: string, files: PdfData, params?: Record<string, unknown>) => {
    const envelope = encodeEnvelope({ files, params });
    const fn = wasmGlobals[func] as (payload: Uint8Array) => Promise<Uint8Array>;
    const res = await fn(envelope);
    return decodeEnvelope(res).files;
  };

  const methods: Record<string, PdfWasmFunction> = {};

  for (const funcName of Object.keys(manifest)) {
    const apiName = funcName.replace(/^pdfcpu/, "");
    const methodName = apiName.charAt(0).toLowerCase() + apiName.slice(1);

    methods[methodName] = async (files: PdfData, params?: Record<string, unknown>) =>
      call(funcName, files, params);
  }

  engineInstance = methods as PdfEngine;

  return engineInstance;
}