export type ApiErrorCode =
  | "VALIDATION_ERROR"
  | "NOT_FOUND"
  | "INTERNAL_ERROR"
  | "AI_PROVIDER_ERROR"
  | "AI_PROVIDER_TIMEOUT"
  | "UNSAFE_QUERY"
  | "UNKNOWN_TOOL";

export type ApiErrorBody = {
  error: {
    code: string;
    message: string;
    details: string[];
  };
};

export type TextPart = {
  type: "text";
  text: string;
};

export type LineRow = {
  label: string;
  value: string;
  detail?: string;
};

export type LinesPart = {
  type: "lines";
  title: string;
  rows: LineRow[];
};

export type TablePart = {
  type: "table";
  columns: string[];
  rows: string[][];
};

export type MessagePart = TextPart | LinesPart | TablePart;

export type PostMessagesRequest = {
  text: string;
  prior_product_ids?: number[];
};

export type PostMessagesResponse = {
  reply: string;
  product_ids: number[];
  parts: MessagePart[];
};

export type HealthResponse = {
  status: "ok";
};

export class ApiError extends Error {
  readonly status: number;
  readonly code: ApiErrorCode | "";
  readonly details: string[];

  constructor(status: number, code: ApiErrorCode | "", message: string, details: string[]) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.details = details;
  }
}
