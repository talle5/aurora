import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import {
  AddAttachmentsParameters,
  DEFAULT_ADD_ATTACHMENTS_PARAMETERS,
} from "@editor/hooks/tools/addAttachments/useAddAttachmentsParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<AddAttachmentsParameters>(
  "addAttachments",
  "attached_output.pdf",
  {
    toFiles: (params, files) => [
      ...files.map((file) => ({ file, role: "input" })),
      ...params.attachments.map((file) => ({ file, role: "attachment" })),
    ],
    toParams: () => ({ collection: false }),
  },
);

export const addAttachmentsOperationConfig = defineCustomTool({
  customProcessor,
  operationType: "addAttachments",
  filePrefix: "addAttachments_",
  defaultParameters: DEFAULT_ADD_ATTACHMENTS_PARAMETERS,
});

export const useAddAttachmentsOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<AddAttachmentsParameters>({
    ...addAttachmentsOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t(
        "addAttachments.error.failed",
        "An error occurred while adding attachments to the PDF.",
      ),
    ),
  });
};
