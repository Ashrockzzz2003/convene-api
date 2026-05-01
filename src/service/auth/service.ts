import { argon2id, hash, verify } from "argon2";
import type {
  ChangePasswordBody,
  ForgotPasswordBody,
  LoginBody,
  RefreshBody,
  ResetPasswordBody,
  UpdateMeBody,
} from "@/api/auth/models";
import { env } from "@/config";
import type { AuthRepo } from "@/datarepo/auth/repo";
import type { UserType } from "@/types/constants";
import { AppError } from "@/utils/errors";
import { hash as hashToken } from "@/utils/hash";
import { createAccessToken, createRefreshToken, verifyRefreshToken } from "@/utils/token";
import { createPasetoToken, verifyPasetoToken } from "@/utils/token/paseto";

const CREDENTIALS_PROVIDER = "credentials";
const PASSWORD_RESET_PURPOSE = "password_reset";

export interface LoginResult {
  user: {
    id: string;
    name: string;
    email: string;
    type: UserType;
  };
  accessToken: string;
  refreshToken: string;
}

export interface RefreshResult extends LoginResult {}

export interface ForgotPasswordResult {
  message: string;
  resetToken?: string;
}

export interface MeResult {
  id: string;
  name: string;
  email: string;
  phone: string;
  type: UserType;
}

export interface AuthService {
  login(input: LoginBody, metadata?: LoginMetadata): Promise<LoginResult>;
  refresh(input: RefreshBody, metadata?: LoginMetadata): Promise<RefreshResult>;
  logout(input: { refreshToken: string; allSessions?: boolean }): Promise<void>;
  forgotPassword(input: ForgotPasswordBody): Promise<ForgotPasswordResult>;
  resetPassword(input: ResetPasswordBody): Promise<void>;
  changePassword(userId: string, input: ChangePasswordBody): Promise<void>;
  me(userId: string): Promise<MeResult>;
  updateMe(userId: string, input: UpdateMeBody): Promise<MeResult>;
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

function getCredentialsAccount(user: {
  accounts: Array<{ id: string; providerId: string; password: string | null }>;
}): { id: string; providerId: string; password: string | null } {
  const account = user.accounts.find((item) => item.providerId === CREDENTIALS_PROVIDER);
  if (!account) {
    throw new AppError("UNAUTHORIZED", { message: "Invalid credentials" });
  }

  return account;
}

export function createAuthService(deps: AuthServiceDeps): AuthService {
  const login = async (input: LoginBody, metadata: LoginMetadata = {}): Promise<LoginResult> => {
    const user = await deps.authRepo.findUserForLoginByEmail(input.email);
    if (!user) {
      throw new AppError("UNAUTHORIZED", { message: "Invalid credentials" });
    }
    if (!user.isActive) {
      throw new AppError("FORBIDDEN", { message: "User account is deactivated" });
    }

    const account = getCredentialsAccount(user);
    if (!account.password) {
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
      token: hashToken(refreshToken),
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

  const refresh = async (
    input: RefreshBody,
    metadata: LoginMetadata = {},
  ): Promise<RefreshResult> => {
    const refreshToken = input?.refreshToken;
    if (!refreshToken) {
      throw new AppError("UNAUTHORIZED", { message: "Missing refresh token" });
    }

    const payload = await verifyRefreshToken<Record<string, unknown>>(refreshToken).catch(() => {
      throw new AppError("UNAUTHORIZED", { message: "Invalid refresh token" });
    });

    const refreshTokenHash = hashToken(refreshToken);
    const session = await deps.authRepo.findSessionByToken(refreshTokenHash);
    if (!session) {
      throw new AppError("UNAUTHORIZED", { message: "Session not found" });
    }

    if (session.expiresAt.getTime() < Date.now()) {
      await deps.authRepo.deleteSessionByToken(refreshTokenHash);
      throw new AppError("UNAUTHORIZED", { message: "Session expired" });
    }

    const user = await deps.authRepo.findUserById(String(payload.sub));
    if (!user) {
      throw new AppError("UNAUTHORIZED", { message: "User not found" });
    }
    if (!user.isActive) {
      await deps.authRepo.deleteSessionByToken(refreshTokenHash);
      throw new AppError("FORBIDDEN", { message: "User account is deactivated" });
    }

    await deps.authRepo.deleteSessionByToken(refreshTokenHash);

    const tokenClaims = {
      sub: user.id,
      email: user.email,
      type: user.type,
    };

    const accessToken = await createAccessToken(tokenClaims);
    const nextRefreshToken = await createRefreshToken(tokenClaims);
    const nextRefreshPayload = await verifyRefreshToken<Record<string, unknown>>(nextRefreshToken);
    const expiresAt = getExpiryFromPayload(nextRefreshPayload);

    await deps.authRepo.createSession({
      userId: user.id,
      token: hashToken(nextRefreshToken),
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
      refreshToken: nextRefreshToken,
    };
  };

  const logout = async (input: { refreshToken: string; allSessions?: boolean }): Promise<void> => {
    const payload = await verifyRefreshToken<Record<string, unknown>>(input.refreshToken).catch(
      () => {
        throw new AppError("UNAUTHORIZED", { message: "Invalid refresh token" });
      },
    );

    if (input.allSessions) {
      await deps.authRepo.deleteSessionsByUserId(String(payload.sub));
      return;
    }

    await deps.authRepo.deleteSessionByToken(hashToken(input.refreshToken));
  };

  const forgotPassword = async (input: ForgotPasswordBody): Promise<ForgotPasswordResult> => {
    const user = await deps.authRepo.findUserByEmail(input.email);
    if (!user) {
      return { message: "If the email exists, a reset link has been sent" };
    }

    const resetToken = await createPasetoToken(
      {
        sub: user.id,
        purpose: PASSWORD_RESET_PURPOSE,
      },
      { expiresIn: "15m" },
    );

    if (env.app.nodeEnv === "production") {
      return { message: "If the email exists, a reset link has been sent" };
    }

    return {
      message: "Password reset token generated",
      resetToken,
    };
  };

  const resetPassword = async (input: ResetPasswordBody): Promise<void> => {
    const payload = await verifyPasetoToken<Record<string, unknown>>(input.token).catch(() => {
      throw new AppError("UNAUTHORIZED", { message: "Invalid reset token" });
    });

    if (payload.purpose !== PASSWORD_RESET_PURPOSE || typeof payload.sub !== "string") {
      throw new AppError("UNAUTHORIZED", { message: "Invalid reset token" });
    }

    const user = await deps.authRepo.findUserById(payload.sub);
    if (!user) {
      throw new AppError("NOT_FOUND", { message: "User not found" });
    }

    const account = getCredentialsAccount(user);
    const passwordHash = await hash(input.password, { type: argon2id });
    await deps.authRepo.updateAccountPasswordByAccountId(account.id, passwordHash);
    await deps.authRepo.deleteSessionsByUserId(user.id);
  };

  const changePassword = async (userId: string, input: ChangePasswordBody): Promise<void> => {
    const user = await deps.authRepo.findUserById(userId);
    if (!user) {
      throw new AppError("NOT_FOUND", { message: "User not found" });
    }

    const account = getCredentialsAccount(user);
    if (!account.password) {
      throw new AppError("UNAUTHORIZED", { message: "Invalid credentials" });
    }

    const matches = await verify(account.password, input.currentPassword);
    if (!matches) {
      throw new AppError("UNAUTHORIZED", { message: "Current password is incorrect" });
    }

    const passwordHash = await hash(input.newPassword, { type: argon2id });
    await deps.authRepo.updateAccountPasswordByAccountId(account.id, passwordHash);
    await deps.authRepo.deleteSessionsByUserId(user.id);
  };

  const me = async (userId: string): Promise<MeResult> => {
    const user = await deps.authRepo.findUserById(userId);
    if (!user) {
      throw new AppError("NOT_FOUND", { message: "User not found" });
    }

    return {
      id: user.id,
      name: user.name,
      email: user.email,
      phone: user.phone,
      type: user.type,
    };
  };

  const updateMe = async (userId: string, input: UpdateMeBody): Promise<MeResult> => {
    const updated = await deps.authRepo.updateUserProfile(userId, {
      name: input.name,
      phone: input.phone,
    });

    return {
      id: updated.id,
      name: updated.name,
      email: updated.email,
      phone: updated.phone,
      type: updated.type,
    };
  };

  return {
    login,
    refresh,
    logout,
    forgotPassword,
    resetPassword,
    changePassword,
    me,
    updateMe,
  };
}
