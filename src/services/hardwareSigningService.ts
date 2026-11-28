export interface HardwareCertificateInfo {
  alias: string;
  subjectCommonName?: string | null;
  issuerCommonName?: string | null;
  expired?: boolean;
  notYetValid?: boolean;
  notAfter?: string | null;
}

export interface Pkcs11LibraryInfo {
  name: string;
  path: string;
}

export interface HardwareSigningCapabilities {
  windowsStoreSupported: boolean;
  pkcs11Supported: boolean;
  detectedLibraries: Pkcs11LibraryInfo[];
}

export async function getHardwareSigningCapabilities(): Promise<HardwareSigningCapabilities> {
  return {
    windowsStoreSupported: false,
    pkcs11Supported: false,
    detectedLibraries: [],
  };
}

export async function listWindowsCertificates(): Promise<
  HardwareCertificateInfo[]
> {
  return [];
}

export async function listPkcs11Certificates(
  ..._args: unknown[]
): Promise<HardwareCertificateInfo[]> {
  return [];
}
