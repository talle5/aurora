import { Alert, Stack, Text } from "@mantine/core";
import { useTranslation } from "react-i18next";
import type { BaseToolProps, ToolComponent } from "@app/types/tool";

const SharedSign: ToolComponent = (_props: BaseToolProps) => {
  const { t } = useTranslation();

  return (
    <Stack p="md" gap="sm">
      <Alert
        color="yellow"
        title={t("sharedSign.unavailable.title", "Shared signing unavailable")}
      >
        <Text size="sm">
          {t(
            "sharedSign.unavailable.description",
            "Shared signing sessions require a backend server and are not available in client-only mode.",
          )}
        </Text>
      </Alert>
    </Stack>
  );
};

export default SharedSign;
