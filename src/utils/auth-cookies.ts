import type { Context } from "elysia";

import { env } from "@/config";
import { defaultAccessExpiresIn, defaultRefreshExpiresIn } from "@/utils/token/config";

export const ACCESS_COOKIE_NAME = "access_token";
export const REFRESH_COOKIE_NAME = "refresh_token";

type SameSite = "strict" | "lax" | "none";

export interface AuthCookieOptions {
  path: string;
  httpOnly: boolean;
  secure: boolean;
  sameSite: SameSite;
}

const defaultCookieOptions: AuthCookieOptions = {
  path: "/",
  httpOnly: true,
  secure: env.app.nodeEnv === "production",
  sameSite: "lax",
};

function parseDurationToSeconds(value: string): number {
  const trimmed = value.trim();
  const match = /^(\d+)([smhd])$/i.exec(trimmed);

  if (!match || !match[1] || !match[2]) {
    throw new Error(`Unsupported duration format: ${value}`);
  }

  const amount = Number(match[1]);
  const unit = match[2].toLowerCase();

  if (unit === "s") return amount;
  if (unit === "m") return amount * 60;
  if (unit === "h") return amount * 60 * 60;
  if (unit === "d") return amount * 60 * 60 * 24;

  throw new Error(`Unsupported duration unit: ${unit}`);
}

function cookieHandle(
  c: Context,
  name: string,
): { value: unknown; set: (value: Record<string, unknown>) => void; remove: () => void } {
  const handle = (
    c.cookie as Record<
      string,
      | { value: unknown; set: (value: Record<string, unknown>) => void; remove: () => void }
      | undefined
    >
  )[name];

  if (!handle) {
    throw new Error(`Missing cookie handle for ${name}`);
  }

  return handle;
}

export function readCookieValue(c: Context, name: string): string | null {
  const cookie = cookieHandle(c, name);
  const value = cookie.value;

  if (typeof value !== "string" || value.length === 0) {
    return null;
  }

  return value;
}

export function setAccessTokenCookie(
  c: Context,
  token: string,
  options: Partial<AuthCookieOptions> = {},
): void {
  const resolved = { ...defaultCookieOptions, ...options };
  const maxAge = parseDurationToSeconds(defaultAccessExpiresIn);

  cookieHandle(c, ACCESS_COOKIE_NAME).set({
    value: token,
    maxAge,
    path: resolved.path,
    httpOnly: resolved.httpOnly,
    secure: resolved.secure,
    sameSite: resolved.sameSite,
  });
}

export function setRefreshTokenCookie(
  c: Context,
  token: string,
  options: Partial<AuthCookieOptions> = {},
): void {
  const resolved = { ...defaultCookieOptions, ...options };
  const maxAge = parseDurationToSeconds(defaultRefreshExpiresIn);

  cookieHandle(c, REFRESH_COOKIE_NAME).set({
    value: token,
    maxAge,
    path: resolved.path,
    httpOnly: resolved.httpOnly,
    secure: resolved.secure,
    sameSite: resolved.sameSite,
  });
}

export function clearAuthCookies(c: Context, path = "/"): void {
  cookieHandle(c, ACCESS_COOKIE_NAME).set({ value: "", maxAge: 0, path });
  cookieHandle(c, REFRESH_COOKIE_NAME).set({ value: "", maxAge: 0, path });
}
