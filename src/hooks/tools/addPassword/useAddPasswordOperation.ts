import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import {
  AddPasswordParameters,
  defaultParameters,
} from "@app/hooks/tools/addPassword/useAddPasswordParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<AddPasswordParameters>(
  "encrypt",
  "protected_output.pdf",
);

export const addPasswordOperationConfig = defineCustomTool({
  customProcessor,
  operationType: "addPassword",
  filePrefix: "addPassword_",
  defaultParameters,
});

export const useAddPasswordOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<AddPasswordParameters>({
    ...addPasswordOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t(
        "addPassword.error.failed",
        "An error occurred while encrypting the PDF.",
      ),
    ),
  });
};
