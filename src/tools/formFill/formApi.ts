function escapeCsvCell(value: string): string {
  if (/[",\r\n]/.test(value)) {
    return `"${value.replace(/"/g, '""')}"`;
  }
  return value;
}

export async function extractFormFieldsCsv(
  _file: File,
  values: Record<string, string>,
): Promise<Blob> {
  const rows = ["field,value"];
  for (const [field, val] of Object.entries(values)) {
    rows.push(`${escapeCsvCell(field)},${escapeCsvCell(String(val ?? ""))}`);
  }
  return new Blob([rows.join("\n")], { type: "text/csv;charset=utf-8" });
}

export async function extractFormFieldsXlsx(
  _file: File,
  _values: Record<string, string>,
): Promise<Blob> {
  throw new Error(
    "XLSX export is not available in client-only mode. Use CSV or JSON export instead.",
  );
}
