import type { Context } from "elysia";

import {
  createAccessToken,
  verifyAccessToken,
  verifyRefreshToken,
} from "@/utils/token";
import {
  ACCESS_COOKIE_NAME,
  REFRESH_COOKIE_NAME,
  clearAuthCookies,
  readCookieValue,
  setAccessTokenCookie,
} from "@/utils/auth-cookies";

export interface AuthSession {
  userId: string;
  accessToken: string;
  refreshToken: string;
  accessClaims: Record<string, unknown>;
  refreshClaims?: Record<string, unknown>;
}

export interface AuthMiddlewareOptions {
  cookiePath?: string;
  verifyRefreshSession?: (refreshClaims: Record<string, unknown>) => Promise<boolean>;
}

type AuthedContext = Context & {
  auth?: AuthSession;
};

function tokenPayloadToClaims(payload: Record<string, unknown>): Record<string, unknown> {
  const { tokenType: _tokenType, ...claims } = payload;
  return claims;
}

function unauthorized(c: Context): { message: string } {
  c.set.status = 401;
  return { message: "Unauthorized" };
}

async function authenticateWithSilentRefresh(
  c: Context,
  options: AuthMiddlewareOptions,
): Promise<AuthSession | null> {
  const accessToken = readCookieValue(c, ACCESS_COOKIE_NAME);

  if (accessToken) {
    try {
      const accessPayload = (await verifyAccessToken<Record<string, unknown>>(accessToken)) as Record<
        string,
        unknown
      >;

      return {
        userId: String(accessPayload.sub),
        accessToken,
        refreshToken: readCookieValue(c, REFRESH_COOKIE_NAME) ?? "",
        accessClaims: tokenPayloadToClaims(accessPayload),
      };
    } catch {
      // Fall through to refresh flow.
    }
  }

  const refreshToken = readCookieValue(c, REFRESH_COOKIE_NAME);
  if (!refreshToken) {
    return null;
  }

  try {
    const refreshPayload = (await verifyRefreshToken<Record<string, unknown>>(refreshToken)) as Record<
      string,
      unknown
    >;

    if (options.verifyRefreshSession) {
      const ok = await options.verifyRefreshSession(refreshPayload);
      if (!ok) {
        clearAuthCookies(c, options.cookiePath ?? "/");
        return null;
      }
    }

    const nextAccessToken = await createAccessToken(tokenPayloadToClaims(refreshPayload) as { sub: string });
    const nextAccessPayload = (await verifyAccessToken<Record<string, unknown>>(nextAccessToken)) as Record<
      string,
      unknown
    >;

    setAccessTokenCookie(c, nextAccessToken);

    return {
      userId: String(nextAccessPayload.sub),
      accessToken: nextAccessToken,
      refreshToken,
      accessClaims: tokenPayloadToClaims(nextAccessPayload),
      refreshClaims: tokenPayloadToClaims(refreshPayload),
    };
  } catch {
    clearAuthCookies(c, options.cookiePath ?? "/");
    return null;
  }
}

export function getAuth(c: Context): AuthSession | null {
  const auth = (c as AuthedContext).auth;
  return auth ?? null;
}

export function optionalAuth(options: AuthMiddlewareOptions = {}) {
  return async (c: Context): Promise<void> => {
    const auth = await authenticateWithSilentRefresh(c, options);
    if (auth) {
      (c as AuthedContext).auth = auth;
    }
  };
}

export function requireAuth(options: AuthMiddlewareOptions = {}) {
  return async (c: Context): Promise<void | { message: string }> => {
    const auth = await authenticateWithSilentRefresh(c, options);

    if (!auth) {
      return unauthorized(c);
    }

    (c as AuthedContext).auth = auth;
  };
}
