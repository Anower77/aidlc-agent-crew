function write(level: "info" | "error", message: string, fields: Record<string, string | number>) {
  console.log(JSON.stringify({ level, message, ...fields }));
}

export function logInfo(message: string, fields: Record<string, string | number>) {
  write("info", message, fields);
}

export function logError(message: string, fields: Record<string, string | number>) {
  write("error", message, fields);
}
