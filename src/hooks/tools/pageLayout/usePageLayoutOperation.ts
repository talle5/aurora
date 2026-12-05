import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import {
  PageLayoutParameters,
  defaultParameters,
  validatePageLayoutParameters,
} from "@app/hooks/tools/pageLayout/usePageLayoutParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<PageLayoutParameters>(
  "pageLayout",
  "page_layout.pdf",
);

export const pageLayoutOperationConfig = defineCustomTool({
  customProcessor,
  validateParams: validatePageLayoutParameters,
  operationType: "pageLayout",
  filePrefix: "pageLayout_",
  defaultParameters,
});

export const usePageLayoutOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<PageLayoutParameters>({
    ...pageLayoutOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t(
        "pageLayout.error.failed",
        "An error occurred while applying page layout to the PDF.",
      ),
    ),
  });
};
