import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { CustomProcessorResult, defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import { CreatePortfolioParameters } from "@editor/hooks/tools/createPortfolio/useCreatePortfolioParameters";

// BYPASS: operação ainda não portada para o motor local (WASM).
// Devolve o arquivo original sem alteração, só pra não quebrar o fluxo da UI.
// ATENÇÃO: o arquivo original tinha um responseHandler/lógica customizada
// (verificar histórico do git) que foi removida neste bypass.
const customProcessor = async (
  _parameters: CreatePortfolioParameters,
  files: File[],
): Promise<CustomProcessorResult> => {
  console.warn('[createPortfolio] operação ainda não implementada localmente — bypass ativo, arquivo devolvido sem alteração');
  return { files, consumedAllInputs: true };
};

export const createPortfolioOperationConfig = defineCustomTool({
  customProcessor,
  operationType: "createPortfolio",
  filePrefix: "portfolio_",
});

export const useCreatePortfolioOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<CreatePortfolioParameters>({
    ...createPortfolioOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t("createPortfolio.error.failed", "An error occurred while creating the PDF portfolio."),
    ),
  });
};
