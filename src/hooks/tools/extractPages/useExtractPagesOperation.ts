import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import {
  ExtractPagesParameters,
  defaultParameters,
  validateExtractPagesParameters,
} from "@app/hooks/tools/extractPages/useExtractPagesParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<ExtractPagesParameters>(
  "collectPages",
  "extracted_pages.pdf",
);

export const extractPagesOperationConfig = defineCustomTool({
  customProcessor,
  validateParams: validateExtractPagesParameters,
  operationType: "extractPages",
  filePrefix: "extractPages_",
  defaultParameters,
});

export const useExtractPagesOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<ExtractPagesParameters>({
    ...extractPagesOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t(
        "extractPages.error.failed",
        "An error occurred while extracting pages from the PDF.",
      ),
    ),
  });
};
