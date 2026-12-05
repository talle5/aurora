export const PROTOCOL_VERSION = 2 as const;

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
  | "singlePage"
  | "split"
  | "collectPages"
  | "pageLayout"
  | "changePermissions"
  | "changeMetadata"
  | "extractBookmarks"
  | "addBookmarks"
  | "overlayPdfs"
  | "addPageNumbers"
  | "addStamp"
  | "addAttachments"
  | "createPortfolio"
  | "importImages";

export interface InputFileEntry {
  file: File;
  role?: string;
}

export interface InputFileDesc {
  role: string;
  name: string;
  mime: string;
  offset: number;
  length: number;
}

export interface ExecRequest {
  op: PdfMethodName;
  files: InputFileDesc[];
  params: Record<string, unknown>;
}

export interface OutputFileDesc {
  name: string;
  mime: string;
  offset: number;
  length: number;
}

export interface ExecResponse {
  ptr: number;
  files: OutputFileDesc[];
  meta?: Record<string, unknown>;
}

export interface PipelineStep {
  op: PdfMethodName;
  params: Record<string, unknown>;
}

export interface PipelineRequest {
  files: InputFileDesc[];
  steps: PipelineStep[];
}

export interface ManifestEntry {
  minFiles: number;
  multiFile: boolean;
}

export interface WasmManifest {
  protocolVersion: number;
  operations: Record<string, ManifestEntry>;
}

export type PdfcpuWorkerRequest =
  | {
      type: "init";
      wasmExecUrl: string;
      wasmModule: WebAssembly.Module;
    }
  | {
      type: "exec";
      id: number;
      op: PdfMethodName;
      files: InputFileEntry[];
      params: Record<string, unknown>;
    }
  | {
      type: "pipeline";
      id: number;
      files: InputFileEntry[];
      steps: PipelineStep[];
    };

export type PdfcpuWorkerResponse =
  | {
      type: "ready";
      manifest: WasmManifest;
    }
  | {
      type: "initError";
      message: string;
    }
  | {
      type: "result";
      id: number;
      files: File[];
      meta?: Record<string, unknown>;
      memBytes: number;
    }
  | {
      type: "error";
      id: number;
      message: string;
      memBytes: number;
    };
