import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import {
  ChangePermissionsParameters,
  defaultParameters,
  validateChangePermissionsParameters,
} from "@app/hooks/tools/changePermissions/useChangePermissionsParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<ChangePermissionsParameters>(
  "changePermissions",
  "permissions_updated.pdf",
);

export const changePermissionsOperationConfig = defineCustomTool({
  customProcessor,
  validateParams: validateChangePermissionsParameters,
  operationType: "changePermissions",
  filePrefix: "changePermissions_",
  defaultParameters,
});

export const useChangePermissionsOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<ChangePermissionsParameters>({
    ...changePermissionsOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t(
        "changePermissions.error.failed",
        "An error occurred while changing PDF permissions.",
      ),
    ),
  });
};
