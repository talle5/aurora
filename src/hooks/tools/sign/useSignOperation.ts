import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { CustomProcessorResult, defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import { SignParameters } from "@editor/hooks/tools/sign/useSignParameters";

// BYPASS: operação ainda não portada para o motor local (WASM).
// Devolve o arquivo original sem alteração, só pra não quebrar o fluxo da UI.
// ATENÇÃO: o arquivo original tinha um responseHandler/lógica customizada
// (verificar histórico do git) que foi removida neste bypass.
const customProcessor = async (
  _parameters: SignParameters,
  files: File[],
): Promise<CustomProcessorResult> => {
  console.warn('[sign] operação ainda não implementada localmente — bypass ativo, arquivo devolvido sem alteração');
  return { files, consumedAllInputs: true };
};

export const signOperationConfig = defineCustomTool({
  customProcessor,
  operationType: "sign",
  filePrefix: "sign_",
});

export const useSignOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<SignParameters>({
    ...signOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t("sign.error.failed", "An error occurred while signing the PDF."),
    ),
  });
};
