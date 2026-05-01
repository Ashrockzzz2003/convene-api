import { type Context } from "elysia";
import type { LoginBody } from "@/api/auth/models";
import type { AuthService } from "@/service/auth/service";
import { notImplemented, sendHttpError } from "@/utils/http";
import { setAccessTokenCookie, setRefreshTokenCookie } from "@/utils/auth-cookies";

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

async function loginImpl(
  c: LoginContext,
  deps: AuthHandlerDeps,
): Promise<LoginSuccessResponse | ReturnType<typeof sendHttpError>> {
  try {
    const result = await deps.authService.login(c.body, {
      ipAddress: c.request.headers.get("x-forwarded-for") ?? undefined,
      userAgent: c.request.headers.get("user-agent") ?? undefined,
    });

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

  const logoutHandler = async (c: Context) => {
    return notImplemented(c);
  };

  const refreshHandler = async (c: Context) => {
    return notImplemented(c);
  };

  const forgotPasswordHandler = async (c: Context) => {
    return notImplemented(c);
  };

  const resetPasswordHandler = async (c: Context) => {
    return notImplemented(c);
  };

  const changePasswordHandler = async (c: Context) => {
    return notImplemented(c);
  };

  const listRolesHandler = async (c: Context) => {
    return notImplemented(c);
  };

  const meHandler = async (c: Context) => {
    return notImplemented(c);
  };

  const updateMeHandler = async (c: Context) => {
    return notImplemented(c);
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
  };
}
