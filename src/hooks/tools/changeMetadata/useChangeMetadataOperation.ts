import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { CustomProcessorResult, defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import { ChangeMetadataParameters } from "@editor/hooks/tools/changeMetadata/useChangeMetadataParameters";

// BYPASS: operação ainda não portada para o motor local (WASM).
// Devolve o arquivo original sem alteração, só pra não quebrar o fluxo da UI.
// ATENÇÃO: o arquivo original tinha um responseHandler/lógica customizada
// (verificar histórico do git) que foi removida neste bypass.
const customProcessor = async (
  _parameters: ChangeMetadataParameters,
  files: File[],
): Promise<CustomProcessorResult> => {
  console.warn('[changeMetadata] operação ainda não implementada localmente — bypass ativo, arquivo devolvido sem alteração');
  return { files, consumedAllInputs: true };
};

export const changeMetadataOperationConfig = defineCustomTool({
  customProcessor,
  operationType: "changeMetadata",
  filePrefix: "changeMetadata_",
});

export const useChangeMetadataOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<ChangeMetadataParameters>({
    ...changeMetadataOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t("changeMetadata.error.failed", "An error occurred while changing the PDF metadata."),
    ),
  });
};
