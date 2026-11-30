export function logInfo(message: string, fields: Record<string, string | number>) {
  console.log(JSON.stringify({ level: "info", message, ...fields }));
}
