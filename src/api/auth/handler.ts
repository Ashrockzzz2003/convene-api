import { type Context } from "elysia";
import type {
  ChangePasswordBody,
  ForgotPasswordBody,
  ListRolesQuery,
  LoginBody,
  LogoutBody,
  RefreshBody,
  ResetPasswordBody,
  UpdateMeBody,
} from "@/api/auth/models";
import type { AuthService } from "@/service/auth/service";
import { clearAuthCookies, readCookieValue, REFRESH_COOKIE_NAME } from "@/utils/auth-cookies";
import { notImplemented, sendHttpError } from "@/utils/http";
import { setAccessTokenCookie, setRefreshTokenCookie } from "@/utils/auth-cookies";
import { verifyAccessToken } from "@/utils/token";
import { AppError } from "@/utils/errors";

export interface AuthHandlerDeps {
  authService: AuthService;
}

interface LoginSuccessResponse {
  user: {
    id: string;
    name: string;
    email: string;
    type: string;
  };
}

type LoginContext = Context & { body: LoginBody };
type RefreshContext = Context & { body: RefreshBody };
type LogoutContext = Context & { body: LogoutBody };
type ForgotPasswordContext = Context & { body: ForgotPasswordBody };
type ResetPasswordContext = Context & { body: ResetPasswordBody };
type ChangePasswordContext = Context & { body: ChangePasswordBody };
type ListRolesContext = Context & { query: ListRolesQuery };
type UpdateMeContext = Context & { body: UpdateMeBody };

function metadataFromContext(c: Context): { ipAddress?: string; userAgent?: string } {
  return {
    ipAddress: c.request.headers.get("x-forwarded-for")?.split(",")[0]?.trim() || undefined,
    userAgent: c.request.headers.get("user-agent") ?? undefined,
  };
}

async function requireUserIdFromAccessToken(c: Context): Promise<string> {
  const accessToken = readCookieValue(c, "access_token");
  if (!accessToken) {
    throw new AppError("UNAUTHORIZED", { message: "Missing access token" });
  }

  const payload = await verifyAccessToken<Record<string, unknown>>(accessToken).catch(() => {
    throw new AppError("UNAUTHORIZED", { message: "Invalid access token" });
  });

  if (typeof payload.sub !== "string" || payload.sub.length === 0) {
    throw new AppError("UNAUTHORIZED", { message: "Invalid access token" });
  }

  return payload.sub;
}

async function loginImpl(
  c: LoginContext,
  deps: AuthHandlerDeps,
): Promise<LoginSuccessResponse | ReturnType<typeof sendHttpError>> {
  try {
    const result = await deps.authService.login(c.body, metadataFromContext(c));

    setAccessTokenCookie(c, result.accessToken);
    setRefreshTokenCookie(c, result.refreshToken);
    c.set.status = 200;

    return {
      user: result.user,
    };
  } catch (error) {
    return sendHttpError(c, error);
  }
}

export function createAuthHandlers(deps: AuthHandlerDeps) {
  const loginHandler = async (c: Context) => {
    return loginImpl(c as LoginContext, deps);
  };

  const refreshHandler = async (c: Context) => {
    try {
      const body = (c as RefreshContext).body;
      const refreshToken = body?.refreshToken ?? readCookieValue(c, REFRESH_COOKIE_NAME) ?? undefined;

      const result = await deps.authService.refresh(
        {
          refreshToken,
        },
        metadataFromContext(c),
      );

      setAccessTokenCookie(c, result.accessToken);
      setRefreshTokenCookie(c, result.refreshToken);
      c.set.status = 200;

      return {
        user: result.user,
      };
    } catch (error) {
      clearAuthCookies(c);
      return sendHttpError(c, error);
    }
  };

  const logoutHandler = async (c: Context) => {
    try {
      const body = (c as LogoutContext).body;
      const refreshToken = readCookieValue(c, REFRESH_COOKIE_NAME);
      if (!refreshToken) {
        clearAuthCookies(c);
        return { message: "Logged out" };
      }

      await deps.authService.logout({
        refreshToken,
        allSessions: body?.allSessions,
      });

      clearAuthCookies(c);
      c.set.status = 200;
      return { message: "Logged out" };
    } catch (error) {
      clearAuthCookies(c);
      return sendHttpError(c, error);
    }
  };

  const forgotPasswordHandler = async (c: Context) => {
    try {
      const body = (c as ForgotPasswordContext).body;
      const result = await deps.authService.forgotPassword(body);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const resetPasswordHandler = async (c: Context) => {
    try {
      const body = (c as ResetPasswordContext).body;
      await deps.authService.resetPassword(body);
      c.set.status = 200;
      return { message: "Password reset successful" };
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const changePasswordHandler = async (c: Context) => {
    try {
      const body = (c as ChangePasswordContext).body;
      const userId = await requireUserIdFromAccessToken(c);
      await deps.authService.changePassword(userId, body);
      clearAuthCookies(c);
      c.set.status = 200;
      return { message: "Password changed successfully" };
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const listRolesHandler = async (c: Context) => {
    try {
      const _query = (c as ListRolesContext).query;
      const result = await deps.authService.listRoles();
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const meHandler = async (c: Context) => {
    try {
      const userId = await requireUserIdFromAccessToken(c);
      const result = await deps.authService.me(userId);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  const updateMeHandler = async (c: Context) => {
    try {
      const body = (c as UpdateMeContext).body;
      const userId = await requireUserIdFromAccessToken(c);
      const result = await deps.authService.updateMe(userId, body);
      c.set.status = 200;
      return result;
    } catch (error) {
      return sendHttpError(c, error);
    }
  };

  return {
    loginHandler,
    logoutHandler,
    refreshHandler,
    forgotPasswordHandler,
    resetPasswordHandler,
    changePasswordHandler,
    listRolesHandler,
    meHandler,
    updateMeHandler,
    notImplemented,
  };
}
