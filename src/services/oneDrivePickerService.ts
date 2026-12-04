import type { AppConfig } from "@editor/types/appConfig";

export interface OneDriveConfig {
  clientId: string;
  tenant: string;
  graphUrl: string;
}

export interface OneDrivePickOptions {
  multiple?: boolean;
  extensions?: string[];
  locale?: string;
  labels?: { title: string; close: string; loading: string };
  folders?: boolean;
}

export interface PickedFolder {
  driveId: string;
  folderId: string;
  name: string;
}

export const ONEDRIVE_REDIRECT_PATH = "msal-redirect.html";

class OneDrivePickerService {
  async initialize(_config: OneDriveConfig): Promise<void> {}

  async pick(
    _options: OneDrivePickOptions = {},
    _auth?: { accountId?: string },
  ): Promise<File[]> {
    return [];
  }

  async pickFolder(
    _options: Omit<OneDrivePickOptions, "multiple" | "extensions" | "folders"> = {},
    _auth?: { accountId?: string },
  ): Promise<PickedFolder | null> {
    return null;
  }
}

const serviceInstance = new OneDrivePickerService();

export function getOneDrivePickerService(): OneDrivePickerService {
  return serviceInstance;
}

export function getOneDriveConfig(
  _appConfig: AppConfig | null | undefined,
): OneDriveConfig | null {
  return null;
}

export function acceptToExtensions(accept?: string): string[] {
  if (!accept) return [];
  return accept
    .split(",")
    .map((part) => part.trim().toLowerCase())
    .filter((part) => part.startsWith("."));
}

export type OneDriveFailure =
  | "popupBlocked"
  | "reconnect"
  | "network"
  | "server";

export function classifyOneDriveFailure(
  _error: unknown,
): OneDriveFailure | null {
  return null;
}

export function isUserCancelled(error: unknown): boolean {
  return (
    (error as { errorCode?: string } | null)?.errorCode === "user_cancelled"
  );
}
