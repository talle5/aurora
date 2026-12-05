import { useTranslation } from "react-i18next";
import { useToolOperation } from "@app/hooks/tools/shared/useToolOperation";
import { createStandardErrorHandler } from "@app/utils/toolErrorHandler";
import { defineCustomTool } from "@app/hooks/tools/shared/toolOperationTypes";
import { EditTableOfContentsParameters } from "@editor/hooks/tools/editTableOfContents/useEditTableOfContentsParameters";
import { serializeBookmarkNodes } from "@editor/utils/editTableOfContents";
import { createCustomProcessor } from "@app/brain/pdf-cpu";

const customProcessor = createCustomProcessor<EditTableOfContentsParameters>(
  "addBookmarks",
  "toc_updated.pdf",
  {
    toParams: (p) => ({
      replaceExisting: p.replaceExisting,
      bookmarks: serializeBookmarkNodes(p.bookmarks),
    }),
  },
);

export const editTableOfContentsOperationConfig = defineCustomTool({
  customProcessor,
  operationType: "editTableOfContents",
  filePrefix: "editTableOfContents_",
});

export const useEditTableOfContentsOperation = () => {
  const { t } = useTranslation();

  return useToolOperation<EditTableOfContentsParameters>({
    ...editTableOfContentsOperationConfig,
    getErrorMessage: createStandardErrorHandler(
      t(
        "editTableOfContents.error.failed",
        "Failed to update the table of contents",
      ),
    ),
  });
};
