import type { ConsumeOptions, ProduceOptions } from "paseto";

import { defaultAccessExpiresIn, defaultRefreshExpiresIn } from "@/utils/token/config";
import { createPasetoToken, verifyPasetoToken } from "@/utils/token/paseto";
import type { AccessTokenPayload, RefreshTokenPayload } from "@/utils/token/types";

export async function createAccessToken<T extends Record<string, unknown>>(
  payload: Omit<T, "tokenType"> & { sub: string },
  options?: Omit<ProduceOptions, "expiresIn"> & { expiresIn?: string },
): Promise<string> {
  return createPasetoToken(
    {
      ...payload,
      tokenType: "access",
    } as AccessTokenPayload<T>,
    {
      expiresIn: defaultAccessExpiresIn,
      ...options,
    },
  );
}

export async function createRefreshToken<T extends Record<string, unknown>>(
  payload: Omit<T, "tokenType"> & { sub: string },
  options?: Omit<ProduceOptions, "expiresIn"> & { expiresIn?: string },
): Promise<string> {
  return createPasetoToken(
    {
      ...payload,
      tokenType: "refresh",
    } as RefreshTokenPayload<T>,
    {
      expiresIn: defaultRefreshExpiresIn,
      ...options,
    },
  );
}

export async function verifyAccessToken<T extends Record<string, unknown>>(
  token: string,
  options?: ConsumeOptions<false>,
): Promise<AccessTokenPayload<T>> {
  const payload = await verifyPasetoToken<AccessTokenPayload<T>>(token, options);

  if (payload.tokenType !== "access") {
    throw new Error("Invalid token type: expected access token");
  }

  return payload;
}

export async function verifyRefreshToken<T extends Record<string, unknown>>(
  token: string,
  options?: ConsumeOptions<false>,
): Promise<RefreshTokenPayload<T>> {
  const payload = await verifyPasetoToken<RefreshTokenPayload<T>>(token, options);

  if (payload.tokenType !== "refresh") {
    throw new Error("Invalid token type: expected refresh token");
  }

  return payload;
}
