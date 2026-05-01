import { Elysia } from "elysia";
import { createAuthHandlers } from "@/api/auth/handler";
import {
  changePasswordRequestValidator,
  forgotPasswordRequestValidator,
  listRolesQuerySchema,
  loginRequestValidator,
  logoutRequestValidator,
  refreshRequestValidator,
  resetPasswordRequestValidator,
  updateMeRequestValidator,
} from "@/api/auth/models";
import { deps } from "@/app/registry";
import { createAuthRepo } from "@/datarepo/auth/repo";
import { createAuthService } from "@/service/auth/service";

const authRepo = createAuthRepo(deps.prisma);
const authService = createAuthService({ authRepo });
const handlers = createAuthHandlers({ authService });

const router = new Elysia({
  prefix: "/auth",
});

router.post("/login", handlers.loginHandler, {
  body: loginRequestValidator,
});

router.post("/logout", handlers.logoutHandler, {
  body: logoutRequestValidator,
});

router.post("/refresh", handlers.refreshHandler, {
  body: refreshRequestValidator,
});

router.post("/forgot-password", handlers.forgotPasswordHandler, {
  body: forgotPasswordRequestValidator,
});

router.post("/reset-password", handlers.resetPasswordHandler, {
  body: resetPasswordRequestValidator,
});

router.post("/change-password", handlers.changePasswordHandler, {
  body: changePasswordRequestValidator,
});

router.get("/roles", handlers.listRolesHandler, {
  query: listRolesQuerySchema,
});

router.get("/me", handlers.meHandler);

router.patch("/me", handlers.updateMeHandler, {
  body: updateMeRequestValidator,
});

export { router as authRouter };
