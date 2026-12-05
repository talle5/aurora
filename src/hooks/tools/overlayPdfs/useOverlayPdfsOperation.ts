import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import {
  OverlayPdfsParameters,
  defaultParameters,
  validateOverlayPdfsParameters,
} from "@app/hooks/tools/overlayPdfs/useOverlayPdfsParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<OverlayPdfsParameters>(
  "overlayPdfs",
  "overlayed_output.pdf",
  {
    toFiles: (params, files) => [
      ...files.map((file) => ({ file, role: "input" })),
      ...params.overlayFiles.map((file) => ({ file, role: "overlay" })),
    ],
    toParams: (p) => ({
      overlayMode: p.overlayMode,
      overlayPosition: p.overlayPosition,
      counts: p.counts,
    }),
  },
);

export const overlayPdfsOperationConfig = defineCustomTool({
  customProcessor,
  validateParams: validateOverlayPdfsParameters,
  operationType: "overlayPdfs",
  filePrefix: "overlayPdfs_",
  defaultParameters,
});

export const useOverlayPdfsOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<OverlayPdfsParameters>({
    ...overlayPdfsOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t(
        "overlayPdfs.error.failed",
        "An error occurred while overlaying PDFs.",
      ),
    ),
  });
};
