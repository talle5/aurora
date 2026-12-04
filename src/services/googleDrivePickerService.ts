import type { AppConfig } from "@editor/types/appConfig";

interface GoogleDriveConfig {
  clientId: string;
  apiKey: string;
  appId: string;
}

interface BackendGoogleDriveConfig {
  enabled?: boolean;
  clientId?: string;
  apiKey?: string;
  appId?: string;
}

interface PickerOptions {
  multiple?: boolean;
  mimeTypes?: string | null;
}

class GoogleDrivePickerService {
  async initialize(_config: GoogleDriveConfig): Promise<void> {}

  async openPicker(_options: PickerOptions = {}): Promise<File[]> {
    return [];
  }

  async openPickerWithToken(
    _accessToken: string,
    _options: PickerOptions = {},
  ): Promise<File[]> {
    return [];
  }

  signOut(): void {}
}

const serviceInstance = new GoogleDrivePickerService();

export function getGoogleDrivePickerService(): GoogleDrivePickerService {
  return serviceInstance;
}

export function isGoogleDriveConfigured(
  _backendConfig?: BackendGoogleDriveConfig | null,
): boolean {
  return false;
}

export function getGoogleDriveConfig(
  _backendConfig?: BackendGoogleDriveConfig | null,
): GoogleDriveConfig | null {
  return null;
}

export function extractGoogleDriveBackendConfig(
  _appConfig: AppConfig | null | undefined,
): BackendGoogleDriveConfig {
  return { enabled: false };
}
