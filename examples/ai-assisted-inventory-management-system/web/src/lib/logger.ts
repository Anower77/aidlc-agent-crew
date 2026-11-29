export function logInfo(message: string): void {
  console.log(JSON.stringify({ level: "info", message }))
}
