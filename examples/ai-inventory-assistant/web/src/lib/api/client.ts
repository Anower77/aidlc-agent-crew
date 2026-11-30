import { readConfig } from "@/lib/config";
import { logError, logInfo } from "@/lib/logger";
import {
  ApiError,
  type ApiErrorCode,
  type HealthResponse,
  type LineRow,
  type MessagePart,
  type PostMessagesRequest,
  type PostMessagesResponse,
} from "@/lib/api/types";

const API_ERROR_CODES: readonly ApiErrorCode[] = [
  "VALIDATION_ERROR",
  "NOT_FOUND",
  "INTERNAL_ERROR",
  "AI_PROVIDER_ERROR",
  "AI_PROVIDER_TIMEOUT",
  "UNSAFE_QUERY",
  "UNKNOWN_TOOL",
];

const MISMATCH = "The shop answer did not match the contract.";

function baseUrl(): string {
  return readConfig().apiUrl.replace(/\/$/, "");
}

function isStringArray(value: unknown): value is string[] {
  return Array.isArray(value) && value.every((item) => typeof item === "string");
}

function isIntegerArray(value: unknown): value is number[] {
  return Array.isArray(value) && value.every((item) => typeof item === "number" && Number.isInteger(item));
}

function isLineRow(value: unknown): value is LineRow {
  if (!value || typeof value !== "object") {
    return false;
  }
  const row = value as Record<string, unknown>;
  if (typeof row.label !== "string" || typeof row.value !== "string") {
    return false;
  }
  if ("detail" in row && row.detail !== undefined && typeof row.detail !== "string") {
    return false;
  }
  return true;
}

function readPart(value: unknown): MessagePart | null {
  if (!value || typeof value !== "object") {
    return null;
  }
  const part = value as Record<string, unknown>;
  if (part.type === "text" && typeof part.text === "string") {
    return { type: "text", text: part.text };
  }
  if (part.type === "lines" && typeof part.title === "string" && Array.isArray(part.rows) && part.rows.every(isLineRow)) {
    return {
      type: "lines",
      title: part.title,
      rows: part.rows.map((row) => {
        const line = row as LineRow;
        return line.detail === undefined ? { label: line.label, value: line.value } : line;
      }),
    };
  }
  if (
    part.type === "table" &&
    isStringArray(part.columns) &&
    Array.isArray(part.rows) &&
    part.rows.every((row) => isStringArray(row))
  ) {
    return { type: "table", columns: part.columns, rows: part.rows };
  }
  return null;
}

function readMessagesResponse(value: unknown): PostMessagesResponse | null {
  if (!value || typeof value !== "object") {
    return null;
  }
  const body = value as Record<string, unknown>;
  if (typeof body.reply !== "string" || !isIntegerArray(body.product_ids) || !Array.isArray(body.parts)) {
    return null;
  }
  const parts: MessagePart[] = [];
  for (const part of body.parts) {
    const parsed = readPart(part);
    if (!parsed) {
      return null;
    }
    parts.push(parsed);
  }
  return { reply: body.reply, product_ids: body.product_ids, parts };
}

function readErrorCode(code: string): ApiErrorCode | null {
  return API_ERROR_CODES.find((known) => known === code) ?? null;
}

function readErrorBody(value: unknown): { code: ApiErrorCode; message: string; details: string[] } | null {
  if (!value || typeof value !== "object") {
    return null;
  }
  const body = value as Record<string, unknown>;
  if (!body.error || typeof body.error !== "object") {
    return null;
  }
  const error = body.error as Record<string, unknown>;
  if (typeof error.code !== "string" || typeof error.message !== "string" || !isStringArray(error.details)) {
    return null;
  }
  const code = readErrorCode(error.code);
  if (!code) {
    return null;
  }
  return { code, message: error.message, details: error.details };
}

function readHealth(value: unknown): HealthResponse | null {
  if (!value || typeof value !== "object") {
    return null;
  }
  const body = value as Record<string, unknown>;
  if (body.status !== "ok") {
    return null;
  }
  return { status: "ok" };
}

async function request(method: "GET" | "POST", path: string, body?: PostMessagesRequest): Promise<unknown> {
  const started = Date.now();
  let response: Response;
  try {
    response = await fetch(`${baseUrl()}${path}`, {
      method,
      headers: {
        Accept: "application/json",
        ...(body ? { "Content-Type": "application/json" } : {}),
      },
      body: body ? JSON.stringify(body) : undefined,
      cache: "no-store",
    });
  } catch {
    const duration_ms = Date.now() - started;
    logError("api_request", { method, path, status: 0, duration_ms });
    throw new ApiError(0, "", "The shop did not answer.", []);
  }

  const duration_ms = Date.now() - started;
  logInfo("api_request", { method, path, status: response.status, duration_ms });

  let payload: unknown;
  try {
    payload = await response.json();
  } catch {
    throw new ApiError(response.status, "", MISMATCH, []);
  }

  if (!response.ok) {
    const parsed = readErrorBody(payload);
    if (!parsed) {
      throw new ApiError(response.status, "", MISMATCH, []);
    }
    throw new ApiError(response.status, parsed.code, parsed.message, parsed.details);
  }

  return payload;
}

export async function getHealth(): Promise<HealthResponse> {
  const payload = await request("GET", "/health");
  const health = readHealth(payload);
  if (!health) {
    throw new ApiError(200, "", MISMATCH, []);
  }
  return health;
}

export async function postMessages(body: PostMessagesRequest): Promise<PostMessagesResponse> {
  const payload = await request("POST", "/v1/messages", body);
  const messages = readMessagesResponse(payload);
  if (!messages) {
    throw new ApiError(200, "", MISMATCH, []);
  }
  return messages;
}
