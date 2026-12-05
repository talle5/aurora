import type { CustomProcessorResult } from "@app/hooks/tools/shared/useToolOperation";
import type {
  InputFileEntry,
  PdfMethodName,
  PipelineStep,
} from "@app/brain/protocol";
import {
  execOperation,
  execPipeline,
  recycleWorker,
  type BridgeResult,
} from "@app/brain/worker-client";

export type { InputFileEntry, PdfMethodName, PipelineStep, BridgeResult };
export { execOperation, execPipeline, recycleWorker };

function normalizeEntries(files: File[] | InputFileEntry[]): InputFileEntry[] {
  if (files.length === 0) {
    return [];
  }
  const first = files[0];
  if (first instanceof File) {
    return (files as File[]).map((file) => ({ file, role: "input" }));
  }
  return files as InputFileEntry[];
}

export async function invokeFiles(
  method: PdfMethodName,
  files: File[] | InputFileEntry[],
  params: Record<string, unknown> = {},
  signal?: AbortSignal,
): Promise<File[]> {
  const res = await execOperation(
    method,
    normalizeEntries(files),
    params,
    signal,
  );
  return res.files;
}

export async function runPipeline(
  files: File[] | InputFileEntry[],
  steps: PipelineStep[],
  signal?: AbortSignal,
): Promise<File[]> {
  const res = await execPipeline(normalizeEntries(files), steps, signal);
  return res.files;
}

export async function invoke(
  method: PdfMethodName,
  files: File[] | InputFileEntry[],
  params: Record<string, unknown> = {},
): Promise<Uint8Array[]> {
  const outFiles = await invokeFiles(method, files, params);
  return Promise.all(
    outFiles.map(async (f) => new Uint8Array(await f.arrayBuffer())),
  );
}

type MultiFileNaming<P> = (
  index: number,
  total: number,
  parameters: P,
  files: File[],
) => { name: string; mimeType: string };

type SimpleOutputName<P> = string | ((parameters: P, files: File[]) => string);

function defaultSerializeParams(p: unknown): Record<string, unknown> {
  if (p !== null && typeof p === "object") {
    return p as Record<string, unknown>;
  }
  return {};
}

export function createCustomProcessor<P>(
  method: PdfMethodName,
  naming?: SimpleOutputName<P> | MultiFileNaming<P>,
  options: {
    multiFile?: boolean;
    mimeType?: string;
    useEngineMetadata?: boolean;
    toParams?: (p: P) => Record<string, unknown>;
    toFiles?: (p: P, files: File[]) => InputFileEntry[];
  } = {},
) {
  const {
    multiFile = false,
    mimeType = "application/pdf",
    useEngineMetadata = false,
    toParams,
    toFiles,
  } = options;

  const resolveParams = toParams ?? defaultSerializeParams;

  return async (
    parameters: P,
    files: File[],
  ): Promise<CustomProcessorResult> => {
    const entries: InputFileEntry[] = toFiles
      ? toFiles(parameters, files)
      : files.map((file) => ({ file, role: "input" }));
    const params = resolveParams(parameters);
    const result = await execOperation(method, entries, params);

    if (useEngineMetadata || naming === undefined) {
      return { files: result.files, consumedAllInputs: true };
    }

    const outFiles = result.files.map((file, i) => {
      let name: string;
      let finalMime = mimeType;

      if (multiFile) {
        const resolved = (naming as MultiFileNaming<P>)(
          i,
          result.files.length,
          parameters,
          files,
        );
        name = resolved.name;
        finalMime = resolved.mimeType;
      } else {
        const simpleName = naming as SimpleOutputName<P>;
        name =
          typeof simpleName === "function"
            ? simpleName(parameters, files)
            : simpleName;
      }

      if (file.name === name && file.type === finalMime) {
        return file;
      }
      return new File([file], name, { type: finalMime });
    });

    return { files: outFiles, consumedAllInputs: true };
  };
}
