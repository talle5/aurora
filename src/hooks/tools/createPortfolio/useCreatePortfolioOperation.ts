import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import {
  CreatePortfolioParameters,
  defaultParameters,
} from "@editor/hooks/tools/createPortfolio/useCreatePortfolioParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<CreatePortfolioParameters>(
  "createPortfolio",
  "portfolio.pdf",
);

export const createPortfolioOperationConfig = defineCustomTool({
  customProcessor,
  operationType: "createPortfolio",
  filePrefix: "portfolio_",
  defaultParameters,
});

export const useCreatePortfolioOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<CreatePortfolioParameters>({
    ...createPortfolioOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t(
        "createPortfolio.error.failed",
        "An error occurred while creating the PDF portfolio.",
      ),
    ),
  });
};
