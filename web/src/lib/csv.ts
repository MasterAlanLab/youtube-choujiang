export type StockRecord = { code: string; expiry: number };

export function parseStockCSV(source: string): StockRecord[] {
  const rows: string[][] = [];
  let row: string[] = [],
    field = "",
    quoted = false;
  source = source.replace(/^\uFEFF/, "").replace(/\r\n?/g, "\n");
  for (let i = 0; i < source.length; i++) {
    const token = source[i];
    if (token === '"') {
      if (quoted && source[i + 1] === '"') {
        field += '"';
        i++;
      } else if (quoted || field === "") quoted = !quoted;
      else throw new Error("Malformed CSV");
    } else if (!quoted && token === ",") {
      row.push(field);
      field = "";
    } else if (!quoted && token === "\n") {
      row.push(field);
      rows.push(row);
      row = [];
      field = "";
    } else field += token;
  }
  if (quoted) throw new Error("Malformed CSV");
  rows.push([...row, field]);
  const nonempty = rows.filter((cells) => cells.some((value) => value.trim()));
  if (nonempty[0]?.[0].trim().toLowerCase() === "code") nonempty.shift();
  return nonempty.map(([code, raw = "", ...rest]) => {
    if (rest.length || !code.trim()) throw new Error("Invalid code");
    const expiry = !raw.trim()
      ? 0
      : /^\d+$/.test(raw.trim())
        ? Number(raw)
        : Date.parse(raw) / 1000;
    if (!Number.isSafeInteger(expiry) || expiry < 0)
      throw new Error("Invalid expiry");
    return { code, expiry };
  });
}

export function exportCSV(name: string, rows: (string | number)[][]) {
  const quote = (raw: string | number) => {
    const value = String(raw);
    const safe = /^[=+\-@\t\r\n]/.test(value.trimStart()) ? "'" + value : value;
    return '"' + safe.replaceAll('"', '""') + '"';
  };
  const csv = rows.map((row) => row.map(quote).join(",")).join("\r\n");
  const url = URL.createObjectURL(
    new Blob(["\uFEFF", csv], { type: "text/csv;charset=utf-8" }),
  );
  const link = document.createElement("a");
  link.href = url;
  link.download = name;
  link.click();
  window.setTimeout(() => URL.revokeObjectURL(url), 1000);
}
