import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import {
  ReorganizePagesParameters,
  defaultReorganizePagesParameters,
} from "@app/hooks/tools/reorganizePages/useReorganizePagesParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<ReorganizePagesParameters>(
  "collectPages",
  "reorganized_pages.pdf",
);

export const reorganizePagesOperationConfig = defineCustomTool({
  customProcessor,
  operationType: "reorganizePages",
  filePrefix: "reorganizePages_",
  defaultParameters: defaultReorganizePagesParameters,
});

export const useReorganizePagesOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<ReorganizePagesParameters>({
    ...reorganizePagesOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t("reorganizePages.error.failed", "Failed to reorganize pages"),
    ),
  });
};
