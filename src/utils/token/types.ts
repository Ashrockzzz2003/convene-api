export type TokenType = "access" | "refresh";

export interface BaseTokenPayload {
  sub: string;
  tokenType: TokenType;
}

export type AccessTokenPayload<T extends Record<string, unknown> = Record<string, unknown>> =
  T & {
    sub: string;
    tokenType: "access";
  };

export type RefreshTokenPayload<T extends Record<string, unknown> = Record<string, unknown>> =
  T & {
    sub: string;
    tokenType: "refresh";
  };
