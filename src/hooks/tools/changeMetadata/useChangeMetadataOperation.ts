import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import {
  ChangeMetadataParameters,
  defaultParameters,
  validateChangeMetadataParameters,
} from "@app/hooks/tools/changeMetadata/useChangeMetadataParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

function formatPdfDate(date: Date | null): string {
  if (!date) return "";
  const pad = (n: number) => String(n).padStart(2, "0");
  return (
    `D:${date.getFullYear()}${pad(date.getMonth() + 1)}${pad(date.getDate())}` +
    `${pad(date.getHours())}${pad(date.getMinutes())}${pad(date.getSeconds())}`
  );
}

const customProcessor = createCustomProcessor<ChangeMetadataParameters>(
  "changeMetadata",
  "metadata_updated.pdf",
  {
    toParams: (p) => ({
      ...p,
      creationDate: formatPdfDate(p.creationDate),
      modificationDate: formatPdfDate(p.modificationDate),
    }),
  },
);

export const changeMetadataOperationConfig = defineCustomTool({
  customProcessor,
  validateParams: validateChangeMetadataParameters,
  operationType: "changeMetadata",
  filePrefix: "changeMetadata_",
  defaultParameters,
});

export const useChangeMetadataOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<ChangeMetadataParameters>({
    ...changeMetadataOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t(
        "changeMetadata.error.failed",
        "An error occurred while updating the PDF metadata.",
      ),
    ),
  });
};
