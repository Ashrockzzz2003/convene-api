import { verify } from "argon2";
import type { LoginBody } from "@/api/auth/models";
import type { AuthRepo } from "@/datarepo/auth/repo";
import { createAccessToken, createRefreshToken, verifyRefreshToken } from "@/utils/token";
import { AppError } from "@/utils/errors";

export interface LoginResult {
  user: {
    id: string;
    name: string;
    email: string;
    type: string;
  };
  accessToken: string;
  refreshToken: string;
}

export interface AuthService {
  login(input: LoginBody, metadata?: LoginMetadata): Promise<LoginResult>;
}

export interface LoginMetadata {
  ipAddress?: string;
  userAgent?: string;
}

export interface AuthServiceDeps {
  authRepo: AuthRepo;
}

function getExpiryFromPayload(payload: Record<string, unknown>): Date {
  const exp = payload.exp;
  if (typeof exp !== "string" && typeof exp !== "number") {
    throw new AppError("INTERNAL_ERROR", {
      message: "Refresh token is missing expiry claim",
    });
  }

  const date = new Date(exp);
  if (Number.isNaN(date.getTime())) {
    throw new AppError("INTERNAL_ERROR", {
      message: "Refresh token has invalid expiry claim",
    });
  }

  return date;
}

export function createAuthService(deps: AuthServiceDeps): AuthService {
  const login = async (input: LoginBody, metadata: LoginMetadata = {}): Promise<LoginResult> => {
    const user = await deps.authRepo.findUserForLoginByEmail(input.email);
    if (!user) {
      throw new AppError("UNAUTHORIZED", { message: "Invalid credentials" });
    }

    const account = user.accounts.find((item) => item.providerId === "credentials");
    if (!account?.password) {
      throw new AppError("UNAUTHORIZED", { message: "Invalid credentials" });
    }

    const passwordOk = await verify(account.password, input.password);
    if (!passwordOk) {
      throw new AppError("UNAUTHORIZED", { message: "Invalid credentials" });
    }

    const tokenClaims = {
      sub: user.id,
      email: user.email,
      type: user.type,
    };

    const accessToken = await createAccessToken(tokenClaims);
    const refreshToken = await createRefreshToken(tokenClaims);
    const refreshPayload = await verifyRefreshToken<Record<string, unknown>>(refreshToken);

    const expiresAt = getExpiryFromPayload(refreshPayload);
    await deps.authRepo.createSession({
      userId: user.id,
      token: refreshToken,
      expiresAt,
      ipAddress: metadata.ipAddress,
      userAgent: metadata.userAgent,
    });

    return {
      user: {
        id: user.id,
        name: user.name,
        email: user.email,
        type: user.type,
      },
      accessToken,
      refreshToken,
    };
  };

  return { login };
}
