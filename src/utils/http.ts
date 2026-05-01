import type { Context } from "elysia";

import { AppError, type ErrorCode, isAppError } from "@/utils/errors";

interface HttpErrorShape {
  message: string;
  code: ErrorCode;
  details?: Record<string, unknown>;
}

const statusByCode: Record<ErrorCode, number> = {
  BAD_REQUEST: 400,
  UNAUTHORIZED: 401,
  FORBIDDEN: 403,
  NOT_FOUND: 404,
  CONFLICT: 409,
  VALIDATION_ERROR: 422,
  RATE_LIMITED: 429,
  DB_ERROR: 500,
  INTERNAL_ERROR: 500,
};

export function sendHttpError(c: Context, error: unknown): HttpErrorShape {
  if (isAppError(error)) {
    c.set.status = statusByCode[error.code];
    return {
      message: error.message,
      code: error.code,
      details: error.details,
    };
  }

  if (error instanceof Error) {
    c.set.status = 500;
    return {
      message: error.message || "Internal Server Error",
      code: "INTERNAL_ERROR",
    };
  }

  c.set.status = 500;
  return {
    message: "Internal Server Error",
    code: "INTERNAL_ERROR",
  };
}

export function ensureAppError(error: unknown): AppError {
  if (isAppError(error)) {
    return error;
  }

  if (error instanceof Error) {
    return new AppError("INTERNAL_ERROR", {
      message: error.message || "Internal Server Error",
      cause: error,
    });
  }

  return new AppError("INTERNAL_ERROR", { message: "Internal Server Error", cause: error });
}

export function notImplemented(c: Context): { message: string } {
  c.set.status = 501;
  return { message: "status-not-implemented" };
}
