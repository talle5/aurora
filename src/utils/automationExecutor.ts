export async function executeAutomationSequence(
  _config: unknown,
  _files: File[],
  _toolRegistry: unknown,
  _onStepStart?: (stepIndex: number, operationName: string) => void,
  _onStepComplete?: (stepIndex: number, resultFiles: File[]) => void,
  _onStepError?: (stepIndex: number, error: string) => void,
): Promise<File[]> {
  throw new Error(
    "Automation sequence execution is not yet available in local WASM mode.",
  );
}
