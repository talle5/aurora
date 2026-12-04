import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import { BookletImpositionParameters } from "@app/hooks/tools/bookletImposition/useBookletImpositionParameters";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<BookletImpositionParameters>(
  "booklet",
  "removed_signatures_output.pdf",
  {
    toParams: (p: BookletImpositionParameters) => {
      const pp: Record<string, string | number | boolean> = {
        border: p.addBorder,
        binding: p.flipOnShortEdge ? "short" : "long",
        ...(p.addGutter ? { margin: p.gutterSize } : {}),
      };
      const value = Object.entries(pp)
        .map(([k, v]) => `${k}:${v}`)
        .join(", ")
        .replaceAll("true", "on")
        .replaceAll("false", "off");
      console.log(value)
      return { pagesPerSheet: p.pagesPerSheet, desc: value }
    }
  }
);


export const bookletImpositionOperationConfig = defineCustomTool({
  customProcessor,
  operationType: "bookletImposition",
  filePrefix: "bookletImposition_",
});

export const useBookletImpositionOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<BookletImpositionParameters>({
    ...bookletImpositionOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t("bookletImposition.error.failed", "An error occurred while creating the booklet imposition."),
    ),
  });
};
