import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import {
  SplitParameters,
  defaultParameters,
  validateSplitParameters,
} from "@app/hooks/tools/split/useSplitParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<SplitParameters>(
  "split",
  undefined,
  { useEngineMetadata: true },
);

export const splitOperationConfig = defineCustomTool({
  customProcessor,
  validateParams: validateSplitParameters,
  operationType: "split",
  filePrefix: "split_",
  defaultParameters,
});

export const useSplitOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<SplitParameters>({
    ...splitOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t("split.error.failed", "An error occurred while splitting the PDF."),
    ),
  });
};
