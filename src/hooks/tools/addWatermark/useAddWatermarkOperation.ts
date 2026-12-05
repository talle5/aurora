import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import { AddWatermarkParameters } from "@app/hooks/tools/addWatermark/useAddWatermarkParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<AddWatermarkParameters>(
  "addWaterMark",
  "watermark.pdf",
  {
    toFiles: (p, files) => {
      const entries = files.map((file) => ({ file, role: "input" }));
      if (p.watermarkType === "image" && p.watermarkImage) {
        entries.push({ file: p.watermarkImage, role: "watermark" });
      }
      return entries;
    },
    toParams: (p: AddWatermarkParameters) => {
      const pp: Record<string, string | number> = {
        points: p.fontSize,
        rotation: p.rotation,
        opacity: p.opacity / 100,
      };
      if (p.watermarkType !== "image") {
        pp.fillColor = p.customColor;
      }
      const value = Object.entries(pp)
        .map(([k, v]) => `${k}:${v}`)
        .join(", ");
      return { watermarkText: p.watermarkText, desc: value };
    },
  },
);

export const addWatermarkOperationConfig = defineCustomTool({
  customProcessor,
  operationType: "watermark",
  filePrefix: "watermark_",
});

export const useAddWatermarkOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<AddWatermarkParameters>({
    ...addWatermarkOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t("watermark.error.failed", "An error occurred while adding watermark to the PDF."),
    ),
  });
};
