import type { ConsumeOptions, ProduceOptions } from "paseto";
import { env } from "../../config";

const defaultIssuer = env.token.pasetoIssuer;
const defaultAudience = env.token.pasetoAudience;

export const defaultAccessExpiresIn = env.token.pasetoAccessTokenExpiresIn;
export const defaultRefreshExpiresIn = env.token.pasetoRefreshTokenExpiresIn;

export function withDefaultClaims<T extends ProduceOptions | ConsumeOptions<boolean> | undefined>(
  options?: T,
): T {
  const resolved = { ...options } as Record<string, unknown>;

  if (defaultIssuer && resolved.issuer === undefined) {
    resolved.issuer = defaultIssuer;
  }

  if (defaultAudience && resolved.audience === undefined) {
    resolved.audience = defaultAudience;
  }

  return resolved as T;
}
